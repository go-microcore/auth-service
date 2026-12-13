// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package redis

import (
	"time"

	"go.microcore.dev/runtime/config/env"
)

const (
	// DefaultBackoffInitial is the default initial backoff
	// duration for roles update subscription.
	DefaultBackoffInitial = 1 * time.Second

	// DefaultBackoffMax is the default maximum backoff
	// duration for roles update subscription.
	DefaultBackoffMax = 30 * time.Second

	// DefaultBackoffMultiplier is the default multiplier
	// for exponential backoff on roles update subscription.
	DefaultBackoffMultiplier = int64(2)
)

type (
	// Config defines roles events configuration.
	Config struct {
		Backoff *ConfigSubscribeRolesUpdateBackoff
	}

	// ConfigSubscribeRolesUpdateBackoff defines subscribe roles update backoff cache configuration.
	ConfigSubscribeRolesUpdateBackoff struct {
		Initial    time.Duration
		Max        time.Duration
		Multiplier int64
	}
)

// NewConfig creates and validates roles events configuration.
func NewConfig() *Config {
	return &Config{
		Backoff: &ConfigSubscribeRolesUpdateBackoff{
			Initial: env.DurDefault(
				"ROLES_SYNC_BACKOFF_INITIAL",
				DefaultBackoffInitial,
			),
			Max: env.DurDefault(
				"ROLES_SYNC_BACKOFF_MAX",
				DefaultBackoffMax,
			),
			Multiplier: env.Int64Default(
				"ROLES_SYNC_BACKOFF_MULTIPLIER",
				DefaultBackoffMultiplier,
			),
		},
	}
}
