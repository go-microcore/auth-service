// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package distributed

import (
	"context"
	"time"
)

type (
	// Distributed defines the interface for distributed token caching.
	Distributed interface {
		// SetToken stores a serialized token with the specified expiration.
		SetToken(
			ctx context.Context,
			key string,
			token []byte,
			exp time.Duration,
		) error

		// GetToken retrieves a serialized token by key.
		GetToken(
			ctx context.Context,
			key string,
		) ([]byte, error)
	}
)
