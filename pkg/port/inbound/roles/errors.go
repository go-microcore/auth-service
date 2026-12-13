// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package roles

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrRoleInvalidID indicates that the role ID is invalid or missing.
	ErrRoleInvalidID = errors.New(
		errors.ErrValidation,
		"invalid role id",
		"INVALID_ROLE_ID",
	)

	// ErrRoleInvalidName indicates that the role name is invalid or missing.
	ErrRoleInvalidName = errors.New(
		errors.ErrValidation,
		"invalid role name",
		"INVALID_ROLE_NAME",
	)

	// ErrRoleInvalidDescription indicates that the role description is
	// invalid or missing.
	ErrRoleInvalidDescription = errors.New(
		errors.ErrValidation,
		"invalid role description",
		"INVALID_ROLE_DESCRIPTION",
	)

	// ErrRoleInsufficientPermissions is returned when the user does not have
	// sufficient permissions to perform the requested action.
	ErrRoleInsufficientPermissions = errors.New(
		errors.ErrPermissionDenied,
		"insufficient permissions",
		"INSUFFICIENT_PERMISSIONS",
	)

	// ErrAuthorizeRoleInvalidRoles indicates the roles provided is invalid.
	ErrAuthorizeRoleInvalidRoles = errors.New(
		errors.ErrValidation,
		"invalid roles",
		"INVALID_ROLES",
	)

	// ErrAuthorizeRoleInvalidService indicates the service provided is invalid.
	ErrAuthorizeRoleInvalidService = errors.New(
		errors.ErrValidation,
		"invalid service",
		"INVALID_SERVICE",
	)

	// ErrAuthorizeRoleInvalidNamespace indicates the namespace provided is invalid.
	ErrAuthorizeRoleInvalidNamespace = errors.New(
		errors.ErrValidation,
		"invalid namespace",
		"INVALID_NAMESPACE",
	)

	// ErrAuthorizeRoleInvalidResource indicates the resource provided is invalid.
	ErrAuthorizeRoleInvalidResource = errors.New(
		errors.ErrValidation,
		"invalid resource",
		"INVALID_RESOURCE",
	)

	// ErrAuthorizeRoleInvalidAction indicates the action provided is invalid.
	ErrAuthorizeRoleInvalidAction = errors.New(
		errors.ErrValidation,
		"invalid action",
		"INVALID_ACTION",
	)

	// ErrRuleInvalidRoleID indicates that the role ID provided in the rule is invalid.
	ErrRuleInvalidRoleID = errors.New(
		errors.ErrValidation,
		"invalid role id",
		"INVALID_ROLE_ID",
	)

	// ErrRuleInvalidService indicates that the service provided in the rule is invalid.
	ErrRuleInvalidService = errors.New(
		errors.ErrValidation,
		"invalid service",
		"INVALID_SERVICE",
	)

	// ErrRuleInvalidNamespace indicates that the namespace provided in the rule is invalid.
	ErrRuleInvalidNamespace = errors.New(
		errors.ErrValidation,
		"invalid namespace",
		"INVALID_NAMESPACE",
	)

	// ErrRuleInvalidResource indicates that the resource provided in the rule is invalid.
	ErrRuleInvalidResource = errors.New(
		errors.ErrValidation,
		"invalid resource",
		"INVALID_RESOURCE",
	)

	// ErrRuleInvalidAction indicates that the action provided in the rule is invalid.
	ErrRuleInvalidAction = errors.New(
		errors.ErrValidation,
		"invalid action",
		"INVALID_ACTION",
	)
)
