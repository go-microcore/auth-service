// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package jwt

import (
	"time"

	"go.microcore.dev/runtime/config/env"
)

const (
	// DefaultCacheServiceTokenTTL defines how long service tokens are cached.
	DefaultCacheServiceTokenTTL = 1 * time.Minute
)

type (
	// Config defines auth configuration.
	Config struct {
		Cache *ConfigCache
	}

	// ConfigCache defines cache configuration.
	ConfigCache struct {
		ServiceTokenTTL time.Duration // TTL for service token cache
	}
)

// NewConfig creates and validates auth configuration.
func NewConfig() *Config {
	return &Config{
		Cache: &ConfigCache{
			ServiceTokenTTL: env.DurDefault(
				"AUTH_CACHE_SERVICE_TOKEN_TTL",
				DefaultCacheServiceTokenTTL,
			),
		},
	}
}
