//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package tokens

import (
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/auth-service/pkg/port/inbound/tokens"
	sessionsrepo "go.microcore.dev/auth-service/pkg/port/outbound/sessions/repository"
	tokensport "go.microcore.dev/auth-service/pkg/port/outbound/tokens"
	"go.microcore.dev/auth-service/pkg/port/outbound/tokens/repository"
	"go.microcore.dev/runtime/log"
	"go.microcore.dev/runtime/messaging"
)

type (
	Options struct {
		Tokens             tokensport.Tokens
		Repository         repository.Repository
		SessionsRepository sessionsrepo.Repository
		MessagingManager   messaging.Manager
	}
)

func Init(opts *Options) (tokens.Tokens, error) {
	wire.Build(
		NewConfig,
		newLogger,
		newService,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("service/tokens")
}

func newService(
	opts *Options,
	config *Config,
	logger *slog.Logger,
) tokens.Tokens {
	return NewService(
		&ServiceConfig{
			Config:             config,
			Logger:             logger,
			Tokens:             opts.Tokens,
			Repository:         opts.Repository,
			SessionsRepository: opts.SessionsRepository,
			MessagingManager:   opts.MessagingManager,
		},
	)
}
