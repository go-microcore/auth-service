// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package redis

import (
	"time"

	"go.microcore.dev/runtime/config/env"
)

const (
	// DefaultBackoffInitial is the default initial backoff
	// duration for policies update subscription.
	DefaultBackoffInitial = 1 * time.Second

	// DefaultBackoffMax is the default maximum backoff
	// duration for policies update subscription.
	DefaultBackoffMax = 30 * time.Second

	// DefaultBackoffMultiplier is the default multiplier
	// for exponential backoff on policies update subscription.
	DefaultBackoffMultiplier = int64(2)
)

type (
	// Config defines policies events configuration.
	Config struct {
		Backoff *ConfigSubscribePoliciesUpdateBackoff
	}

	// ConfigSubscribePoliciesUpdateBackoff defines subscribe policies update backoff cache configuration.
	ConfigSubscribePoliciesUpdateBackoff struct {
		Initial    time.Duration
		Max        time.Duration
		Multiplier int64
	}
)

// NewConfig creates and validates policies events configuration.
func NewConfig() *Config {
	return &Config{
		Backoff: &ConfigSubscribePoliciesUpdateBackoff{
			Initial: env.DurDefault(
				"POLICIES_SYNC_BACKOFF_INITIAL",
				DefaultBackoffInitial,
			),
			Max: env.DurDefault(
				"POLICIES_SYNC_BACKOFF_MAX",
				DefaultBackoffMax,
			),
			Multiplier: env.Int64Default(
				"POLICIES_SYNC_BACKOFF_MULTIPLIER",
				DefaultBackoffMultiplier,
			),
		},
	}
}
