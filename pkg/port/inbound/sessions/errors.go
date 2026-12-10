// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package sessions

import (
	"go.microcore.dev/runtime/errors"
)

var (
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
)
