// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package sync

import (
	"context"
)

type (
	// Sync defines the policies sync contract.
	Sync interface {
		SubPoliciesUpdate(ctx context.Context, handler PoliciesUpdateHandler)
		PubPoliciesUpdate(ctx context.Context, event PoliciesUpdateEvent) error
	}
)
