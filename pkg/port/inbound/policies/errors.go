// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package policies

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrAuthorizePoliciesInvalidService indicates the service provided is invalid.
	ErrAuthorizePoliciesInvalidService = errors.New(
		errors.ErrValidation,
		"invalid service",
		"INVALID_SERVICE",
	)

	// ErrAuthorizePoliciesInvalidNamespace indicates the namespace provided is invalid.
	ErrAuthorizePoliciesInvalidNamespace = errors.New(
		errors.ErrValidation,
		"invalid namespace",
		"INVALID_NAMESPACE",
	)

	// ErrAuthorizePoliciesInvalidResource indicates the resource provided is invalid.
	ErrAuthorizePoliciesInvalidResource = errors.New(
		errors.ErrValidation,
		"invalid resource",
		"INVALID_RESOURCE",
	)

	// ErrAuthorizePoliciesInvalidAction indicates the action provided is invalid.
	ErrAuthorizePoliciesInvalidAction = errors.New(
		errors.ErrValidation,
		"invalid action",
		"INVALID_ACTION",
	)
)
