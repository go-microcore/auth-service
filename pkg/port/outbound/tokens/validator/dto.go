// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package validator

import (
	"crypto/ed25519"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"go.microcore.dev/auth-service/pkg/domain"
)

type (
	// ParseTokenData contains the data required to parse and validate a token.
	ParseTokenData struct {
		Token     string
		PublicKey ed25519.PublicKey
		Issuer    string
	}

	// Token stores decoded JWT data.
	Token struct {
		ID          uuid.UUID        `json:"id"`
		TokenType   domain.TokenType `json:"tokenType"`
		AccountID   *uint64          `json:"accountId,omitempty"`
		ServiceID   *string          `json:"serviceId,omitempty"`
		Device      *string          `json:"device,omitempty"`
		Expires     *time.Time       `json:"expires,omitempty"`
		Roles       []string         `json:"roles"`
		MFARequired bool             `json:"mfaRequired"`
		Issued      time.Time        `json:"issued"`
		Issuer      string           `json:"issuer"`
		Audience    []string         `json:"audience"`
	}

	// JwtTokenClaims defines custom JWT claims for account and service tokens.
	JwtTokenClaims struct {
		jwt.RegisteredClaims                  // Standard JWT claims (iss, exp, iat, etc.)
		SubjectType          domain.TokenType `json:"subType"`
		Device               string           `json:"device,omitempty"`
		Roles                []string         `json:"roles"`
		MFARequired          bool             `json:"mfaRequire"`
	}
)
