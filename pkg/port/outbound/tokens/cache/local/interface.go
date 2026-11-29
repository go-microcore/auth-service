// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package local

import (
	"time"
)

type (
	// Local defines the interface for local token caching.
	Local interface {
		// Get retrieves a cached value by key.
		Get(key string) (any, bool)

		// Set stores a value with the specified time-to-live.
		Set(key string, result any, ttl time.Duration)
	}
)
