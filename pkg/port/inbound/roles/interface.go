// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package roles

import (
	"context"

	"go.microcore.dev/auth-service/pkg/domain"
)

type (
	// Roles defines the roles usecase contract.
	Roles interface {
		// Roles

		CreateRole(
			ctx context.Context,
			data CreateRoleData,
		) (*domain.Role, error)

		SearchRoles(
			ctx context.Context,
			data SearchRolesData,
		) (*SearchRolesResult, error)

		UpdateRole(
			ctx context.Context,
			id string,
			data UpdateRoleData,
		) error

		DeleteRole(
			ctx context.Context,
			id string,
		) error

		AuthorizeRoles(
			ctx context.Context,
			data AuthorizeRolesData,
		) error

		// Rules

		CreateRule(
			ctx context.Context,
			data CreateRuleData,
		) (*domain.Rule, error)

		SearchRules(
			ctx context.Context,
			data SearchRulesData,
		) (*SearchRulesResult, error)

		UpdateRule(
			ctx context.Context,
			id uint64,
			data UpdateRuleData,
		) error

		DeleteRule(
			ctx context.Context,
			id uint64,
		) error
	}
)
