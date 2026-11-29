//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package tokens

import (
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/auth-service/pkg/port/outbound/tokens"
	"go.microcore.dev/auth-service/pkg/port/outbound/tokens/validator"
	"go.microcore.dev/runtime/log"
)

type (
	Options struct {
		Validator validator.Validator
	}
)

func Init(opts *Options) (tokens.Tokens, error) {
	wire.Build(
		NewConfig,
		newLogger,
		newAdapter,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("adapter/outbound/tokens")
}

func newAdapter(
	config *Config,
	opts *Options,
	logger *slog.Logger,
) tokens.Tokens {
	return NewAdapter(
		&AdapterConfig{
			Config:    config,
			Logger:    logger,
			Validator: opts.Validator,
		},
	)
}
