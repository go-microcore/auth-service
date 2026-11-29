// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrInvalidService indicates the service is invalid.
	ErrInvalidService = errors.New(
		errors.ErrValidation,
		"invalid service",
		"INVALID_SERVICE",
	)

	// ErrInvalidNamespace indicates the namespace is invalid.
	ErrInvalidNamespace = errors.New(
		errors.ErrValidation,
		"invalid namespace",
		"INVALID_NAMESPACE",
	)

	// ErrInvalidResource indicates the resource is invalid.
	ErrInvalidResource = errors.New(
		errors.ErrValidation,
		"invalid resource",
		"INVALID_RESOURCE",
	)

	// ErrInvalidAction indicates the action is invalid.
	ErrInvalidAction = errors.New(
		errors.ErrValidation,
		"invalid action",
		"INVALID_ACTION",
	)

	// ErrInvalidAccess indicates the access is invalid.
	ErrInvalidAccess = errors.New(
		errors.ErrValidation,
		"invalid access",
		"INVALID_ACCESS",
	)

	// ErrInvalidRequireMFA indicates the access is invalid.
	ErrInvalidRequireMFA = errors.New(
		errors.ErrValidation,
		"invalid require mfa",
		"INVALID_REQUIRE_MFA",
	)

	// ErrInvalidTokenType indicates the token type is invalid.
	ErrInvalidTokenType = errors.New(
		errors.ErrValidation,
		"invalid token type",
		"INVALID_TOKEN_TYPE",
	)

	// ErrInvalidPolicyFields indicates the token type is invalid.
	ErrInvalidPolicyFields = errors.New(
		errors.ErrValidation,
		"invalid policy fields",
		"INVALID_POLICY_FIELDS",
	)

	// ErrPolicyAlreadyExists indicates an policy already exists.
	ErrPolicyAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"policy already exist",
		"POLICY_ALREADY_EXIST",
	)

	// ErrPolicyNotFound indicates the owning policy was not found.
	ErrPolicyNotFound = errors.New(
		errors.ErrNotFound,
		"policy not found",
		"POLICY_NOT_FOUND",
	)
)
