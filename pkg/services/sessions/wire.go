//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package sessions

import (
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/auth-service/pkg/port/inbound/sessions"
	"go.microcore.dev/auth-service/pkg/port/outbound/sessions/repository"
	"go.microcore.dev/runtime/log"
)

type (
	Options struct {
		Repository repository.Repository
	}
)

func Init(opts *Options) (sessions.Sessions, error) {
	wire.Build(
		newLogger,
		newService,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("service/sessions")
}

func newService(
	opts *Options,
	logger *slog.Logger,
) sessions.Sessions {
	return NewService(
		&ServiceConfig{
			Logger:     logger,
			Repository: opts.Repository,
		},
	)
}
