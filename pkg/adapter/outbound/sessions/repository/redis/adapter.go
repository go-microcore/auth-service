// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package redis

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"go.microcore.dev/auth-service/pkg/domain"
	"go.microcore.dev/auth-service/pkg/port/outbound/sessions/repository"
	"go.microcore.dev/runtime/db/redis"
)

type (
	// AdapterConfig provides sessions repository adapter configuration.
	AdapterConfig struct {
		Logger       *slog.Logger
		RedisManager redis.Manager
	}

	adapter struct {
		logger       *slog.Logger
		redisManager redis.Manager
	}
)

// NewAdapter creates a new instance of the adapter.
func NewAdapter(config *AdapterConfig) repository.Repository {
	return &adapter{
		logger:       config.Logger,
		redisManager: config.RedisManager,
	}
}

// NewSession creates a new user session.
func (a *adapter) NewSession(
	ctx context.Context,
	accountID uint64,
	session *domain.Session,
	expire time.Duration,
) error {
	sessionKey := fmt.Sprintf("auth:sessions:%d:%s", accountID, session.Device)
	devicesKey := fmt.Sprintf("auth:devices:%d", accountID)

	// Set session
	if err := a.redisManager.Client().HSet(ctx, sessionKey, map[string]any{
		"jti":             session.JTI,
		"issued":          session.Issued,
		"location":        session.Metadata.Location,
		"ip":              session.Metadata.IP,
		"user_agent":      session.Metadata.UserAgent,
		"os_full_name":    session.Metadata.OSFullName,
		"os_name":         session.Metadata.OSName,
		"os_version":      session.Metadata.OSVersion,
		"platform":        session.Metadata.Platform,
		"model":           session.Metadata.Model,
		"browser_name":    session.Metadata.BrowserName,
		"browser_version": session.Metadata.BrowserVersion,
		"engine_name":     session.Metadata.EngineName,
		"engine_version":  session.Metadata.EngineVersion,
	}).Err(); err != nil {
		return fmt.Errorf("set: %w", err)
	}

	// Expire session
	if err := a.redisManager.Client().
		Expire(ctx, sessionKey, expire).
		Err(); err != nil {
		return fmt.Errorf("expire: %w", err)
	}

	// Add device
	if err := a.redisManager.Client().
		SAdd(ctx, devicesKey, session.Device).
		Err(); err != nil {
		return fmt.Errorf("add device: %w", err)
	}

	return nil
}

// RefreshSession updates a session's JTI and TTL.
func (a *adapter) RefreshSession(
	ctx context.Context,
	accountID uint64,
	device string,
	jti string,
	expire time.Duration,
) error {
	key := fmt.Sprintf("auth:sessions:%d:%s", accountID, device)

	// Set jti
	if err := a.redisManager.Client().
		HSet(ctx, key, "jti", jti).
		Err(); err != nil {
		return fmt.Errorf("set jti: %w", err)
	}

	// Set expire
	if err := a.redisManager.Client().
		Expire(ctx, key, expire).
		Err(); err != nil {
		return fmt.Errorf("set expire: %w", err)
	}

	return nil
}

// DeleteSession deletes a user session and device.
func (a *adapter) DeleteSession(
	ctx context.Context,
	accountID uint64,
	device string,
) error {
	sessionKey := fmt.Sprintf("auth:sessions:%d:%s", accountID, device)
	devicesKey := fmt.Sprintf("auth:devices:%d", accountID)

	// Delete session
	if err := a.redisManager.Client().
		Del(ctx, sessionKey).
		Err(); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}

	// Delete device
	if err := a.redisManager.Client().
		SRem(ctx, devicesKey, device).
		Err(); err != nil {
		return fmt.Errorf("delete device: %w", err)
	}

	return nil
}

// GetSession retrieves a user session by device.
func (a *adapter) GetSession(
	ctx context.Context,
	accountID uint64,
	device string,
) (*domain.Session, error) {
	sessionKey := fmt.Sprintf("auth:sessions:%d:%s", accountID, device)

	data, err := a.redisManager.
		Client().
		HGetAll(ctx, sessionKey).
		Result()
	if err != nil {
		return nil, fmt.Errorf("get: %w", err)
	}

	if len(data) == 0 {
		return nil, repository.ErrSessionNotFound
	}

	return &domain.Session{
		Device: device,
		JTI:    data["jti"],
		Issued: data["issued"],
		Metadata: domain.SessionMetadata{
			Location:       data["location"],
			IP:             data["ip"],
			UserAgent:      data["user_agent"],
			OSFullName:     data["os_full_name"],
			OSName:         data["os_name"],
			OSVersion:      data["os_version"],
			Platform:       data["platform"],
			Model:          data["model"],
			BrowserName:    data["browser_name"],
			BrowserVersion: data["browser_version"],
			EngineName:     data["engine_name"],
			EngineVersion:  data["engine_version"],
		},
	}, nil
}

// GetSessions returns active user sessions.
func (a *adapter) GetSessions(
	ctx context.Context,
	accountID uint64,
) ([]domain.Session, error) {
	devicesKey := fmt.Sprintf("auth:devices:%d", accountID)

	devices, err := a.redisManager.
		Client().
		SMembers(ctx, devicesKey).
		Result()
	if err != nil {
		return nil, fmt.Errorf("get: %w", err)
	}

	res := make([]domain.Session, 0, len(devices))
	for i := range devices {
		session, err := a.GetSession(ctx, accountID, devices[i])
		if err != nil && !errors.Is(err, repository.ErrSessionNotFound) {
			return nil, fmt.Errorf("get session: %w", err)
		}

		if session == nil {
			// Remove expired device from Set
			_ = a.redisManager.Client().SRem(ctx, devicesKey, devices[i])
		} else {
			res = append(res, *session)
		}
	}

	return res, nil
}

// UpsertSession creates a new session or updates an existing one.
func (a *adapter) UpsertSession(
	ctx context.Context,
	data repository.UpsertSessionData,
) (bool, error) {
	session, err := a.GetSession(ctx, data.AccountID, data.Device)
	if err != nil && !errors.Is(err, repository.ErrSessionNotFound) {
		return false, fmt.Errorf("get session: %w", err)
	}

	if session == nil {
		if err := a.NewSession(
			ctx,
			data.AccountID,
			&domain.Session{
				Device:   data.Device,
				JTI:      data.JTI,
				Issued:   time.Now().Format(time.RFC3339),
				Metadata: data.Metadata,
			},
			data.Expire,
		); err != nil {
			return false, fmt.Errorf("new session: %w", err)
		}

		return true, nil
	}

	if err := a.RefreshSession(
		ctx,
		data.AccountID,
		data.Device,
		data.JTI,
		data.Expire,
	); err != nil {
		return false, fmt.Errorf("refresh session: %w", err)
	}

	return false, nil
}
