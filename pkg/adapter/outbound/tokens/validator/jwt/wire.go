//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package jwt

import (
	"fmt"
	"log/slog"

	"github.com/google/wire"
	distributedcache "go.microcore.dev/auth-service/pkg/port/outbound/tokens/cache/distributed"
	localcache "go.microcore.dev/auth-service/pkg/port/outbound/tokens/cache/local"
	"go.microcore.dev/auth-service/pkg/port/outbound/tokens/projection"
	"go.microcore.dev/auth-service/pkg/port/outbound/tokens/validator"
	"go.microcore.dev/runtime/log"
)

type (
	Options struct {
		LocalCache localcache.Local
		DistrCache distributedcache.Distributed
		Projection projection.Projection
	}
)

func Init(opts *Options) (validator.Validator, error) {
	wire.Build(
		NewConfig,
		newLogger,
		newAdapter,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("adapter/outbound/tokens/validator/jwt")
}

func newAdapter(
	config *Config,
	opts *Options,
	logger *slog.Logger,
) (validator.Validator, error) {
	t, err := NewAdapter(
		&AdapterConfig{
			Config:     config,
			Logger:     logger,
			LocalCache: opts.LocalCache,
			DistrCache: opts.DistrCache,
			Projection: opts.Projection,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("new tokens jwt validator: %w", err)
	}

	return t, nil
}
