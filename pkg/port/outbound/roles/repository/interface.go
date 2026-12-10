// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"context"

	"go.microcore.dev/auth-service/pkg/domain"
)

type (
	// Repository defines the roles repository contract.
	Repository interface {
		// Roles

		CreateRole(
			ctx context.Context,
			data CreateRoleData,
		) (*domain.Role, error)

		SearchRoles(
			ctx context.Context,
			data SearchRolesData,
		) ([]domain.Role, error)

		UpdateRole(
			ctx context.Context,
			id string,
			data UpdateRoleData,
		) error

		DeleteRole(
			ctx context.Context,
			id string,
		) error

		// Rules

		CreateRule(
			ctx context.Context,
			data CreateRuleData,
		) (*domain.Rule, error)

		SearchRules(
			ctx context.Context,
			data SearchRulesData,
		) ([]domain.Rule, error)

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
