// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrInvalidName indicates the name is invalid.
	ErrInvalidName = errors.New(
		errors.ErrValidation,
		"invalid name",
		"INVALID_NAME",
	)

	// ErrInvalidRoles indicates the roles is invalid.
	ErrInvalidRoles = errors.New(
		errors.ErrValidation,
		"invalid roles",
		"INVALID_ROLES",
	)

	// ErrInvalidDescription indicates the description is invalid.
	ErrInvalidDescription = errors.New(
		errors.ErrValidation,
		"invalid description",
		"INVALID_DESCRIPTION",
	)

	// ErrServiceTokenExist indicates that a service access token with the given
	// name already exists.
	ErrServiceTokenExist = errors.New(
		errors.ErrAlreadyExists,
		"service token exist",
		"STATIC_TOKEN_EXIST",
	)

	// ErrServiceTokenNotFound is returned when a requested service access
	// token does not exist.
	ErrServiceTokenNotFound = errors.New(
		errors.ErrNotFound,
		"service token not found",
		"STATIC_TOKEN_NOT_FOUND",
	)
)
