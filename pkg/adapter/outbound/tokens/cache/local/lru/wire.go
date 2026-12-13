//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package lru

import (
	"fmt"
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/auth-service/pkg/port/outbound/tokens/cache/local"
	"go.microcore.dev/runtime/log"
)

type (
	Options struct{}
)

func Init(opts *Options) (local.Local, error) {
	wire.Build(
		NewConfig,
		newLogger,
		newAdapter,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("adapter/outbound/tokens/cache/local/lru")
}

func newAdapter(
	config *Config,
	opts *Options,
	logger *slog.Logger,
) (local.Local, error) {
	с, err := NewAdapter(
		&AdapterConfig{
			Config: config,
			Logger: logger,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("new tokens local lru cache: %w", err)
	}

	return с, nil
}
