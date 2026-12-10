//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package projection

import (
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/auth-service/pkg/port/outbound/policies/projection"
	"go.microcore.dev/auth-service/pkg/port/outbound/policies/repository"
	"go.microcore.dev/runtime/log"
)

type (
	Options struct {
		Repository repository.Repository
	}
)

func Init(opts *Options) (projection.Projection, error) {
	wire.Build(
		newLogger,
		newAdapter,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("adapter/outbound/policies/projection")
}

func newAdapter(
	opts *Options,
	logger *slog.Logger,
) projection.Projection {
	return NewAdapter(
		&AdapterConfig{
			Logger:     logger,
			Repository: opts.Repository,
		},
	)
}
