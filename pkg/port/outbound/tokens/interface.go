// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package tokens

import (
	"context"

	"go.microcore.dev/auth-service/pkg/domain"
)

type (
	// Tokens defines the outbound token generation contract.
	Tokens interface {
		IssueAccessToken(
			ctx context.Context,
			data IssueTokenData,
		) (*IssueTokenResult, error)

		IssueRefreshToken(
			ctx context.Context,
			data IssueTokenData,
		) (*IssueTokenResult, error)

		ParseAccessToken(
			ctx context.Context,
			token string,
		) (*domain.Token, error)

		ParseRefreshToken(
			ctx context.Context,
			token string,
		) (*domain.Token, error)
	}
)
