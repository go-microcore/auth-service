// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package tokens

import (
	"github.com/google/uuid"
	"go.microcore.dev/auth-service/pkg/domain"
)

type (
	// Data

	// IssueTokensData holds information needed to authenticate a user and create tokens.
	IssueTokensData struct {
		AccountID   uint64
		Roles       []string
		MFARequired bool
		Device      string
		Metadata    domain.SessionMetadata
	}

	// IssueServiceTokenData holds data to create a service access token.
	IssueServiceTokenData struct {
		Name        string
		Roles       []string
		Description string
	}

	// SearchServiceTokenData holds criteria to filter service access tokens.
	SearchServiceTokenData struct {
		ID   []uuid.UUID
		Name []string
	}

	// Results

	// IssueTokensResult contains tokens and session info after authentication.
	IssueTokensResult struct {
		Access      string
		Refresh     string
		MFARequired bool
		NewDevice   bool
	}

	// RenewTokensResult contains renewed access and refresh tokens.
	RenewTokensResult struct {
		Access      string
		Refresh     string
		MFARequired bool
	}

	// IssueServiceTokenResult contains the issued secret and service token payload.
	IssueServiceTokenResult struct {
		Secret string
		Token  domain.ServiceToken
	}

	// SearchServiceTokenResult represents a stored service access token with metadata.
	SearchServiceTokenResult struct {
		Tokens []domain.ServiceToken
	}

	// TokensUpdateEvent identifies a token change kind.
	TokensUpdateEvent string
)

const (
	// TokenCreated indicates a token was created.
	TokenCreated TokensUpdateEvent = "token.created"
	// TokenDeleted indicates a token was deleted.
	TokenDeleted TokensUpdateEvent = "token.deleted"
)
