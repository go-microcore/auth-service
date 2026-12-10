//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package migrate

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/runtime/db/postgres"
	postgresclient "go.microcore.dev/runtime/db/postgres/client"
	"go.microcore.dev/runtime/log"
	"go.microcore.dev/runtime/telemetry"
)

func Init(ctx context.Context, opts *Options) (*Migrate, error) {
	wire.Build(
		NewConfig,
		newLogger,
		newTelemetryManager,
		newPostgresManager,
		newMigrate,
	)
	return nil, nil
}

func newLogger(
	cfg *Config,
) *slog.Logger {
	return log.New(cfg.ServiceName)
}

func newTelemetryManager(
	ctx context.Context,
	cfg *Config,
) (telemetry.Manager, error) {
	if cfg.Telemetry.Enabled {
		manager, err := telemetry.NewDefaultInsecureOtlpGrpc(
			ctx,
			cfg.Telemetry.Server,
			cfg.ServiceName,
		)
		if err != nil {
			return nil, fmt.Errorf("init telemetry manager: %w", err)
		}
		return manager, nil
	}
	return nil, nil
}

func newPostgresManager(
	cfg *Config,
	telemetryManager telemetry.Manager,
) (postgres.Manager, error) {
	manager, err := postgres.New(
		postgres.WithClientOptions(
			postgresclient.WithPostgresDSN(
				fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
					cfg.Postgres.Host,
					cfg.Postgres.Port,
					cfg.Postgres.User,
					cfg.Postgres.Password,
					cfg.Postgres.DB,
					cfg.Postgres.SSL,
				),
			),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("init postgres manager: %w", err)
	}
	if cfg.Telemetry.Enabled {
		if err := manager.SetTelemetryManager(telemetryManager); err != nil {
			return nil, fmt.Errorf("init postgres manager: set telemetry manager: %w", err)
		}
	}
	return manager, nil
}

func newMigrate(
	config *Config,
	logger *slog.Logger,
	postgres postgres.Manager,
) *Migrate {
	return &Migrate{
		Config:   config,
		Logger:   logger,
		Postgres: postgres,
	}
}
