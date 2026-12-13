// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"github.com/google/uuid"
)

type (
	// Data

	// CreateServiceTokenData represents the input data for creating a service access token.
	CreateServiceTokenData struct {
		ID          uuid.UUID
		Name        string
		Roles       []string
		Description string
	}

	// SearchServiceTokensData represents the filter parameters for querying service access tokens.
	SearchServiceTokensData struct {
		ID   []uuid.UUID
		Name []string
	}
)
