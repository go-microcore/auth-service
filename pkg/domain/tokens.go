// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package domain

import (
	"time"

	"github.com/google/uuid"
)

type (
	// Token stores decoded JWT data.
	Token struct {
		ID          uuid.UUID
		TokenType   TokenType
		AccountID   *uint64
		ServiceID   *string
		Device      *string
		Expires     *time.Time
		Roles       []string
		MFARequired bool
		Issued      time.Time
		Issuer      string
		Audience    []string
	}

	// ServiceToken stores a reusable service token payload.
	ServiceToken struct {
		ID          uuid.UUID
		Name        string
		Roles       []string
		Description string
		Created     time.Time
	}

	// TokenType is the token type.
	TokenType string
)

const (
	// TokenTypeAccount indicates the account token type.
	TokenTypeAccount TokenType = "TOKEN_TYPE_ACCOUNT"
	// TokenTypeService indicates the service token type.
	TokenTypeService TokenType = "TOKEN_TYPE_SERVICE"
)
