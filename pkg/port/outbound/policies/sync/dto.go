// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package sync

import (
	"context"
)

type (
	// PoliciesUpdateHandler processes a policies update notification.
	PoliciesUpdateHandler func(ctx context.Context) error

	// PoliciesUpdateEvent identifies a policies change kind.
	PoliciesUpdateEvent string
)

const (
	// PolicyCreated indicates a policy was created.
	PolicyCreated PoliciesUpdateEvent = "policy.created"
	// PolicyUpdated indicates a policy was updated.
	PolicyUpdated PoliciesUpdateEvent = "policy.updated"
	// PolicyDeleted indicates a policy was deleted.
	PolicyDeleted PoliciesUpdateEvent = "policy.deleted"
)
