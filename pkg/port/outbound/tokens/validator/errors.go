// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package validator

import (
	"go.microcore.dev/runtime/errors"
)

// ErrInvalidToken is returned when a JWT or access token is invalid.
var ErrInvalidToken = errors.New(
	errors.ErrUnauthenticated,
	"invalid token",
	"INVALID_TOKEN",
)
