// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package migrate

import (
	"go.microcore.dev/runtime/config/env"
)

const (
	// DefaultServiceName is the default name of the service.
	DefaultServiceName = "microcore.dev/service/auth/service/migrate"

	// Telemetry

	// DefaultTelemetryEnabled is the default value for enabling telemetry.
	DefaultTelemetryEnabled = false

	// DefaultTelemetryServer is the default telemetry server address.
	DefaultTelemetryServer = "localhost:4317"

	// Postgres

	// DefaultPostgresHost is the default Postgres host.
	DefaultPostgresHost = "localhost"

	// DefaultPostgresPort is the default Postgres port.
	DefaultPostgresPort = "5432"

	// DefaultPostgresUser is the default Postgres user.
	DefaultPostgresUser = "postgres"

	// DefaultPostgresPassword is the default Postgres password.
	DefaultPostgresPassword = "password"

	// DefaultPostgresDB is the default Postgres database name.
	DefaultPostgresDB = "postgres"

	// DefaultPostgresSSL is the default Postgres SSL mode.
	DefaultPostgresSSL = "disable"
)

type (
	// Config defines the migrate configuration.
	Config struct {
		ServiceName string
		Telemetry   *TelemetryConfig
		Postgres    *PostgresConfig
	}

	// TelemetryConfig defines the telemetry configuration.
	TelemetryConfig struct {
		Enabled bool
		Server  string
	}

	// PostgresConfig defines the Postgres configuration.
	PostgresConfig struct {
		Host     string
		Port     string
		User     string
		Password string
		DB       string
		SSL      string
	}
)

// NewConfig creates and validates a migrate configuration.
func NewConfig() *Config {
	return &Config{
		ServiceName: env.StrDefault("SERVICE_NAME", DefaultServiceName),
		Telemetry: &TelemetryConfig{
			Enabled: env.BoolDefault("TELEMETRY_ENABLED", DefaultTelemetryEnabled),
			Server:  env.StrDefault("TELEMETRY_SERVER", DefaultTelemetryServer),
		},
		Postgres: &PostgresConfig{
			Host:     env.StrDefault("POSTGRES_HOST", DefaultPostgresHost),
			Port:     env.StrDefault("POSTGRES_PORT", DefaultPostgresPort),
			User:     env.StrDefault("POSTGRES_USER", DefaultPostgresUser),
			Password: env.StrDefault("POSTGRES_PASSWORD", DefaultPostgresPassword),
			DB:       env.StrDefault("POSTGRES_DB", DefaultPostgresDB),
			SSL:      env.StrDefault("POSTGRES_SSL", DefaultPostgresSSL),
		},
	}
}
