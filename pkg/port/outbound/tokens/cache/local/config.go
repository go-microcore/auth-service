// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package local

import (
	"go.microcore.dev/runtime/config/env"
)

const (
	// DefaultCacheSize specifies the default size for local token cache.
	DefaultCacheSize = int(1000)
)

type (
	// Config defines auth configuration.
	Config struct {
		Size int // Max items in local token cache
	}
)

// NewConfig creates and validates auth configuration.
func NewConfig() *Config {
	return &Config{
		Size: env.IntDefault(
			"AUTH_TOKENS_LOCAL_CACHE_SIZE",
			DefaultCacheSize,
		),
	}
}
