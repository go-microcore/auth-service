// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package reconciler

import (
	"time"

	"go.microcore.dev/runtime/config/env"
)

const (
	// DefaultInterval is the default interval for periodic
	// policies cache synchronization.
	DefaultInterval = 5 * time.Minute
)

type (
	// Config defines policies events configuration.
	Config struct {
		Interval time.Duration
	}
)

// NewConfig creates and validates policies events configuration.
func NewConfig() *Config {
	return &Config{
		Interval: env.DurDefault(
			"POLICIES_RECONCILER_INTERVAL",
			DefaultInterval,
		),
	}
}
