// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package tokens

import (
	"time"

	"go.microcore.dev/runtime/config/env"
)

const (
	// DefaultJWTAccessTTL defines the default TTL for access JWT tokens.
	DefaultJWTAccessTTL = 15 * time.Minute

	// DefaultJWTRefreshTTL defines the default TTL for refresh JWT tokens.
	DefaultJWTRefreshTTL = 360 * time.Hour
)

type (
	// Config defines the tokens service configuration.
	Config struct {
		JWT *ConfigJWT
	}

	// ConfigJWT defines jwt configuration.
	ConfigJWT struct {
		AccessTTL  time.Duration // Access token expiration
		RefreshTTL time.Duration // Refresh token expiration
	}
)

// NewConfig creates and validates a tokens service configuration.
func NewConfig() *Config {
	return &Config{
		JWT: &ConfigJWT{
			AccessTTL: env.DurDefault(
				"AUTH_JWT_ACCESS_TTL",
				DefaultJWTAccessTTL,
			),
			RefreshTTL: env.DurDefault(
				"AUTH_JWT_REFRESH_TTL",
				DefaultJWTRefreshTTL,
			),
		},
	}
}
