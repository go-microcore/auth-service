// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrRoleExistID is returned when trying to create a role with an ID that
	// already exists.
	ErrRoleExistID = errors.New(
		errors.ErrAlreadyExists,
		"role exist id",
		"ROLE_EXIST_ID",
	)

	// ErrRuleExist is returned when trying to create a rule with an details that
	// already exists.
	ErrRuleExist = errors.New(
		errors.ErrAlreadyExists,
		"rule exist",
		"RULE_EXIST",
	)

	// ErrRoleNotFound is returned when a role with the specified ID does not exist.
	ErrRoleNotFound = errors.New(
		errors.ErrNotFound,
		"role not found",
		"ROLE_NOT_FOUND",
	)

	// ErrRuleNotFound indicates that the requested rule does not exist.
	ErrRuleNotFound = errors.New(
		errors.ErrNotFound,
		"rule not found",
		"RULE_NOT_FOUND",
	)
)
