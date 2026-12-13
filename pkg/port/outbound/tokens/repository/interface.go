// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"context"

	"github.com/google/uuid"
	"go.microcore.dev/auth-service/pkg/domain"
)

type (
	// Repository defines persistence operations for service (long-lived) access tokens,
	// which are independent from standard JWT-based authentication tokens.
	Repository interface {
		CreateServiceToken(
			ctx context.Context,
			data CreateServiceTokenData,
		) (*domain.ServiceToken, error)

		SearchServiceTokens(
			ctx context.Context,
			data SearchServiceTokensData,
		) ([]domain.ServiceToken, error)

		DeleteServiceToken(
			ctx context.Context,
			id uuid.UUID,
		) error

		ExistServiceToken(
			ctx context.Context,
			id uuid.UUID,
		) (bool, error)
	}
)
