// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package tokens

import (
	"context"

	"github.com/google/uuid"
	"go.microcore.dev/auth-service/pkg/domain"
)

type (
	// Tokens defines the tokens usecase contract.
	Tokens interface {
		// Tokens

		IssueTokens(
			ctx context.Context,
			data IssueTokensData,
		) (*IssueTokensResult, error)

		RenewTokens(
			ctx context.Context,
			refreshToken string,
		) (*RenewTokensResult, error)

		ParseToken(
			ctx context.Context,
			token string,
		) (*domain.Token, error)

		// Service tokens

		IssueServiceToken(
			ctx context.Context,
			data IssueServiceTokenData,
		) (*IssueServiceTokenResult, error)

		SearchServiceTokens(
			ctx context.Context,
			data SearchServiceTokenData,
		) (*SearchServiceTokenResult, error)

		DeleteServiceToken(
			ctx context.Context,
			id uuid.UUID,
		) error
	}
)
