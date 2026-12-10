// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package projection

import (
	"context"

	"github.com/gobwas/glob"
)

type (
	// Projection defines the roles projection contract.
	Projection interface {
		// Build rebuilds the projection snapshot from the source of truth.
		Build(ctx context.Context) error

		// Snapshot returns the current compiled projection snapshot.
		Snapshot() (map[string][]glob.Glob, error)
	}
)
