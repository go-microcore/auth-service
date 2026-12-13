// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package tokens

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrRefreshTokenAlreadyUsed indicates that the provided refresh token has
	// already been used.
	ErrRefreshTokenAlreadyUsed = errors.New(
		errors.ErrFailedPrecondition,
		"token already used",
		"TOKEN_ALREADY_USED",
	)

	// ErrIssueRequestExpired indicates that the issue request is no longer valid.
	ErrIssueRequestExpired = errors.New(
		errors.ErrFailedPrecondition,
		"token already used",
		"ISSUE_REQUEST_EXPIRED",
	)

	// ErrInvalidAccountID indicates that the account ID is invalid.
	ErrInvalidAccountID = errors.New(
		errors.ErrValidation,
		"invalid account id",
		"INVALID_ACCOUNT_ID",
	)

	// ErrInvalidDevice indicates that the device identifier is invalid.
	ErrInvalidDevice = errors.New(
		errors.ErrValidation,
		"invalid device",
		"INVALID_DEVICE",
	)

	// ErrInvalidRefreshToken indicates that the refresh token is invalid.
	ErrInvalidRefreshToken = errors.New(
		errors.ErrValidation,
		"invalid refresh token",
		"INVALID_REFRESH_TOKEN",
	)

	// ErrInvalidToken indicates that the token is invalid.
	ErrInvalidToken = errors.New(
		errors.ErrValidation,
		"invalid token",
		"INVALID_TOKEN",
	)

	// ErrInvalidName indicates that the name is invalid.
	ErrInvalidName = errors.New(
		errors.ErrValidation,
		"invalid name",
		"INVALID__NAME",
	)

	// ErrInvalidRoles indicates that the role list is invalid.
	ErrInvalidRoles = errors.New(
		errors.ErrValidation,
		"invalid roles",
		"INVALID_ROLES",
	)

	// ErrInvalidDescription indicates that the description is invalid.
	ErrInvalidDescription = errors.New(
		errors.ErrValidation,
		"invalid description",
		"INVALID_DESCRIPTION",
	)
)
