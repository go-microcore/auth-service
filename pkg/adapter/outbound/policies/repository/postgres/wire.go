//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package postgres

import (
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/auth-service/pkg/port/outbound/policies/repository"
	"go.microcore.dev/runtime/db/postgres"
	"go.microcore.dev/runtime/log"
)

type (
	Options struct {
		PostgresManager postgres.Manager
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
	return log.New("adapter/outbound/policies/repository/postgres")
}

func newAdapter(
	opts *Options,
	logger *slog.Logger,
) repository.Repository {
	return NewAdapter(
		&AdapterConfig{
			Logger:          logger,
			PostgresManager: opts.PostgresManager,
		},
	)
}
