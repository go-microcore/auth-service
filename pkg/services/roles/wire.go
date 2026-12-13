//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package roles

import (
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/auth-service/pkg/port/inbound/roles"
	"go.microcore.dev/auth-service/pkg/port/outbound/roles/projection"
	"go.microcore.dev/auth-service/pkg/port/outbound/roles/repository"
	"go.microcore.dev/auth-service/pkg/port/outbound/roles/sync"
	"go.microcore.dev/runtime/log"
	"go.microcore.dev/runtime/messaging"
)

type (
	Options struct {
		Repository       repository.Repository
		Projection       projection.Projection
		Sync             sync.Sync
		MessagingManager messaging.Manager
	}
)

func Init(opts *Options) (roles.Roles, error) {
	wire.Build(
		newLogger,
		newService,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("services/roles")
}

func newService(
	opts *Options,
	logger *slog.Logger,
) roles.Roles {
	return NewService(
		&ServiceConfig{
			Logger:           logger,
			Repository:       opts.Repository,
			Projection:       opts.Projection,
			Sync:             opts.Sync,
			MessagingManager: opts.MessagingManager,
		},
	)
}
