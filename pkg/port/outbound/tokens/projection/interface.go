// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package projection

import (
	"context"

	"github.com/google/uuid"
)

type (
	// Projection defines the interface for querying the service tokens projection.
	Projection interface {
		// ExistServiceToken reports whether a service token exists in the projection.
		ExistServiceToken(
			ctx context.Context,
			id uuid.UUID,
		) (bool, error)
	}
)
