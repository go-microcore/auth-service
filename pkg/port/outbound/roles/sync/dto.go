// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package sync

import (
	"context"
)

type (
	// RolesUpdateHandler processes a role update notification.
	RolesUpdateHandler func(ctx context.Context) error

	// RolesUpdateEvent identifies a role or rule change kind.
	RolesUpdateEvent string
)

const (
	// RoleCreated indicates a role was created.
	RoleCreated RolesUpdateEvent = "role.created"
	// RoleUpdated indicates a role was updated.
	RoleUpdated RolesUpdateEvent = "role.updated"
	// RoleDeleted indicates a role was deleted.
	RoleDeleted RolesUpdateEvent = "role.deleted"

	// RuleCreated indicates a rule was created.
	RuleCreated RolesUpdateEvent = "rule.created"
	// RuleUpdated indicates a rule was updated.
	RuleUpdated RolesUpdateEvent = "rule.updated"
	// RuleDeleted indicates a rule was deleted.
	RuleDeleted RolesUpdateEvent = "rule.deleted"
)
