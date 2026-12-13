// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package validator

import (
	"context"
)

type (
	// Validator defines the interface for parsing and validating tokens.
	Validator interface {
		ParseToken(
			ctx context.Context,
			data *ParseTokenData,
		) (*Token, error)
	}
)
