// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package sessions

import (
	"context"
	"fmt"
	"log/slog"

	"go.microcore.dev/auth-service/pkg/port/inbound/sessions"
	"go.microcore.dev/auth-service/pkg/port/outbound/sessions/repository"
)

type (
	// ServiceConfig provides tokens service configuration.
	ServiceConfig struct {
		Logger     *slog.Logger
		Repository repository.Repository
	}

	service struct {
		logger     *slog.Logger
		repository repository.Repository
	}
)

// NewService creates a new instance of the service.
func NewService(config *ServiceConfig) sessions.Sessions {
	return &service{
		logger:     config.Logger,
		repository: config.Repository,
	}
}

// TerminateDeviceSession ends the session on a selected user device.
func (s *service) TerminateDeviceSession(
	ctx context.Context,
	data sessions.TerminateDeviceSessionData,
) error {
	// Validate
	if data.AccountID == 0 {
		return sessions.ErrInvalidAccountID
	}

	if data.Device == "" {
		return sessions.ErrInvalidDevice
	}

	if err := s.repository.DeleteSession(
		ctx,
		data.AccountID,
		data.Device,
	); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}

	return nil
}

// TerminateAccountSessions ends all active sessions for a account across all devices.
func (s *service) TerminateAccountSessions(
	ctx context.Context,
	accountID uint64,
) error {
	// Validate
	if accountID == 0 {
		return sessions.ErrInvalidAccountID
	}

	// Get sessions
	items, err := s.repository.GetSessions(ctx, accountID)
	if err != nil {
		return fmt.Errorf("get sessions: %w", err)
	}

	// Delete sessions
	for i := range items {
		if err := s.repository.DeleteSession(
			ctx,
			accountID,
			items[i].Device,
		); err != nil {
			return fmt.Errorf("delete session: %w", err)
		}
	}

	return nil
}

// ListAccountSessions returns all active sessions for a user.
func (s *service) ListAccountSessions(
	ctx context.Context,
	accountID uint64,
) (*sessions.ListSessionsResult, error) {
	// Validate
	if accountID == 0 {
		return nil, sessions.ErrInvalidAccountID
	}

	// Get sessions
	items, err := s.repository.GetSessions(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("get sessions: %w", err)
	}

	return &sessions.ListSessionsResult{
		Sessions: items,
	}, nil
}
