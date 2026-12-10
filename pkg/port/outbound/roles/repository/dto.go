// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

type (
	// Data

	// CreateRoleData holds the input data for creating a new role.
	CreateRoleData struct {
		ID          string
		Name        string
		Description string
		IsSystem    bool
		IsService   bool
	}

	// SearchRolesData holds optional filters for querying roles.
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
)
