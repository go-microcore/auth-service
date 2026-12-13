//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package redis

import (
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/auth-service/pkg/port/outbound/sessions/repository"
	"go.microcore.dev/runtime/db/redis"
	"go.microcore.dev/runtime/log"
)

type (
	Options struct {
		RedisManager redis.Manager
	}
)

func Init(opts *Options) (repository.Repository, error) {
	wire.Build(
		newLogger,
		newAdapter,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("adapter/outbound/sessions/repository/redis")
}

func newAdapter(
	opts *Options,
	logger *slog.Logger,
) repository.Repository {
	return NewAdapter(
		&AdapterConfig{
			Logger:       logger,
			RedisManager: opts.RedisManager,
		},
	)
}
