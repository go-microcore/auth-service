// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package redis

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"go.microcore.dev/auth-service/pkg/port/outbound/tokens/cache/distributed"
	"go.microcore.dev/runtime/db/redis"
)

type (
	// AdapterConfig provides service tokens distributed cache adapter configuration.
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
func NewAdapter(config *AdapterConfig) (distributed.Distributed, error) {
	// Validate
	if config == nil {
		return nil, errors.New("config is nil")
	}

	if config.RedisManager == nil {
		return nil, errors.New("redis manager is nil")
	}

	return &adapter{
		logger:       config.Logger,
		redisManager: config.RedisManager,
	}, nil
}

// SetToken stores a token payload in Redis with the configured expiry.
func (a *adapter) SetToken(
	ctx context.Context,
	key string,
	token []byte,
	exp time.Duration,
) error {
	if err := a.redisManager.Client().
		Set(ctx, key, token, exp).
		Err(); err != nil {
		return fmt.Errorf("set: %w", err)
	}

	return nil
}

// GetToken reads a token payload from Redis by key.
func (a *adapter) GetToken(
	ctx context.Context,
	key string,
) ([]byte, error) {
	token, err := a.redisManager.
		Client().
		Get(ctx, key).
		Result()
	if err != nil {
		return nil, fmt.Errorf("get: %w", err)
	}

	return []byte(token), nil
}
