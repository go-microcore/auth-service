// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package migrate_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.microcore.dev/auth-service/internal/app/migrate"
)

func TestNewConfig(t *testing.T) {
	t.Setenv("SERVICE_NAME", "service")

	t.Setenv("TELEMETRY_ENABLED", "true")
	t.Setenv("TELEMETRY_SERVER", "url")

	t.Setenv("POSTGRES_HOST", "host")
	t.Setenv("POSTGRES_PORT", "port")
	t.Setenv("POSTGRES_USER", "user")
	t.Setenv("POSTGRES_PASSWORD", "password")
	t.Setenv("POSTGRES_DB", "db")
	t.Setenv("POSTGRES_SSL", "ssl")

	cfg := migrate.NewConfig()

	require.Equal(t, "service", cfg.ServiceName)

	require.True(t, cfg.Telemetry.Enabled)
	require.Equal(t, "url", cfg.Telemetry.Server)

	require.Equal(t, "host", cfg.Postgres.Host)
	require.Equal(t, "port", cfg.Postgres.Port)
	require.Equal(t, "user", cfg.Postgres.User)
	require.Equal(t, "password", cfg.Postgres.Password)
	require.Equal(t, "db", cfg.Postgres.DB)
	require.Equal(t, "ssl", cfg.Postgres.SSL)
}

//nolint:paralleltest // uses environment variables
func TestNewConfig_Default(t *testing.T) {
	cfg := migrate.NewConfig()

	require.Equal(t, migrate.DefaultServiceName, cfg.ServiceName)

	require.Equal(t, migrate.DefaultTelemetryEnabled, cfg.Telemetry.Enabled)
	require.Equal(t, migrate.DefaultTelemetryServer, cfg.Telemetry.Server)

	require.Equal(t, migrate.DefaultPostgresHost, cfg.Postgres.Host)
	require.Equal(t, migrate.DefaultPostgresPort, cfg.Postgres.Port)
	require.Equal(t, migrate.DefaultPostgresUser, cfg.Postgres.User)
	require.Equal(t, migrate.DefaultPostgresPassword, cfg.Postgres.Password)
	require.Equal(t, migrate.DefaultPostgresDB, cfg.Postgres.DB)
	require.Equal(t, migrate.DefaultPostgresSSL, cfg.Postgres.SSL)
}
