//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package redis

import (
	"fmt"
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/auth-service/pkg/port/outbound/tokens/cache/distributed"
	"go.microcore.dev/runtime/db/redis"
	"go.microcore.dev/runtime/log"
)

type (
	Options struct {
		RedisManager redis.Manager
	}
)

func Init(opts *Options) (distributed.Distributed, error) {
	wire.Build(
		newLogger,
		newAdapter,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("adapter/outbound/tokens/cache/distributed/redis")
}

func newAdapter(
	opts *Options,
	logger *slog.Logger,
) (distributed.Distributed, error) {
	с, err := NewAdapter(
		&AdapterConfig{
			Logger:       logger,
			RedisManager: opts.RedisManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("new tokens distributed redis cache: %w", err)
	}

	return с, nil
}
