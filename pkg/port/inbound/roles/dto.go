// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package roles

import (
	"go.microcore.dev/auth-service/pkg/domain"
)

type (
	// Data

	// CreateRoleData represents the input data required to create a new role.
	CreateRoleData struct {
		ID          string
		Name        string
		Description string
		IsSystem    bool
		IsService   bool
	}

	// SearchRolesData represents the criteria for filtering roles.
	SearchRolesData struct {
		ID        []string
		Name      []string
		IsSystem  *bool
		IsService *bool
	}

	// UpdateRoleData represents partial role update.
	UpdateRoleData struct {
		ID          *string
		Name        *string
		Description *string
		IsSystem    *bool
		IsService   *bool
	}

	// AuthorizeRolesData represents the data needed to check roles authorization.
	AuthorizeRolesData struct {
		Roles     []string
		Service   string
		Namespace string
		Resource  string
		Action    string
	}

	// CreateRuleData holds the input data needed to create a new rule.
	CreateRuleData struct {
		RoleID    string
		Service   string
		Namespace string
		Resource  string
		Action    string
	}

	// SearchRulesData holds optional filters for querying rules.
	SearchRulesData struct {
		ID        []uint64
		RoleID    []string
		Service   []string
		Namespace []string
		Resource  []string
		Action    []string
	}

	// UpdateRuleData represents partial rule update.
	UpdateRuleData struct {
		RoleID    *string
		Service   *string
		Namespace *string
		Resource  *string
		Action    *string
	}

	// Results

	// SearchRolesResult represents the result of filtering roles.
	SearchRolesResult struct {
		Roles []domain.Role
	}

	// SearchRulesResult represents the result of a filtered rules query.
	SearchRulesResult struct {
		Rules []domain.Rule
	}
)
