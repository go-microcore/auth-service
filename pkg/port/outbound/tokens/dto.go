// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package tokens

import (
	"time"

	"go.microcore.dev/auth-service/pkg/domain"
)

type (
	// Data

	// IssueTokenData represents the data required to generate new access and refresh tokens.
	IssueTokenData struct {
		TokenType   domain.TokenType
		AccountID   *uint64
		ServiceID   *string
		Device      *string
		Expires     *time.Duration
		Roles       []string
		MFARequired bool
	}

	// Results

	// IssueTokenResult contains the signed secret and token metadata.
	IssueTokenResult struct {
		Secret string
		Token  domain.Token
	}
)
