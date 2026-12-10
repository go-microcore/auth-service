//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package policies

import (
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/auth-service/pkg/port/inbound/policies"
	"go.microcore.dev/auth-service/pkg/port/outbound/policies/projection"
	"go.microcore.dev/auth-service/pkg/port/outbound/policies/repository"
	"go.microcore.dev/auth-service/pkg/port/outbound/policies/sync"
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

func Init(opts *Options) (policies.Policies, error) {
	wire.Build(
		newLogger,
		newService,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("service/policies")
}

func newService(
	opts *Options,
	logger *slog.Logger,
) policies.Policies {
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
