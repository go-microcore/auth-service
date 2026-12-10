// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package sync

import (
	"context"
)

type (
	// Sync defines the roles sync contract.
	Sync interface {
		SubRolesUpdate(ctx context.Context, handler RolesUpdateHandler)
		PubRolesUpdate(ctx context.Context, event RolesUpdateEvent) error
	}
)
