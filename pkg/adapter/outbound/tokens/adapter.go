// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package tokens

import (
	"context"
	"crypto/ed25519"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"go.microcore.dev/auth-service/pkg/domain"
	"go.microcore.dev/auth-service/pkg/port/outbound/tokens"
	"go.microcore.dev/auth-service/pkg/port/outbound/tokens/validator"
)

type (
	// AdapterConfig provides roles repository adapter configuration.
	AdapterConfig struct {
		Config    *Config
		Logger    *slog.Logger
		Validator validator.Validator
	}

	adapter struct {
		config    *Config
		logger    *slog.Logger
		validator validator.Validator
	}
)

// NewAdapter creates a new instance of the adapter.
func NewAdapter(config *AdapterConfig) tokens.Tokens {
	return &adapter{
		config:    config.Config,
		logger:    config.Logger,
		validator: config.Validator,
	}
}

// IssueAccessToken creates a signed access token for the request data.
func (a *adapter) IssueAccessToken(
	ctx context.Context,
	data tokens.IssueTokenData,
) (*tokens.IssueTokenResult, error) {
	token, err := a.issueToken(ctx, data, a.config.JWT.AccessPrivateKey)
	if err != nil {
		return nil, fmt.Errorf("issue token: %w", err)
	}

	return token, nil
}

// IssueRefreshToken creates a signed refresh token for the request data.
func (a *adapter) IssueRefreshToken(
	ctx context.Context,
	data tokens.IssueTokenData,
) (*tokens.IssueTokenResult, error) {
	token, err := a.issueToken(ctx, data, a.config.JWT.RefreshPrivateKey)
	if err != nil {
		return nil, fmt.Errorf("issue token: %w", err)
	}

	return token, nil
}

// ParseAccessToken parses a JWT access token.
func (a *adapter) ParseAccessToken(
	ctx context.Context,
	token string,
) (*domain.Token, error) {
	return a.parseToken(ctx, token, a.config.JWT.AccessPublicKey)
}

// ParseRefreshToken parses a JWT refresh token.
func (a *adapter) ParseRefreshToken(
	ctx context.Context,
	token string,
) (*domain.Token, error) {
	return a.parseToken(ctx, token, a.config.JWT.RefreshPublicKey)
}

// issueToken generates a JWT token with given claims.
func (a *adapter) issueToken(
	_ context.Context,
	data tokens.IssueTokenData,
	key ed25519.PrivateKey,
) (*tokens.IssueTokenResult, error) {
	id := uuid.New()
	now := time.Now()

	// Create claims
	claims := &validator.JwtTokenClaims{
		SubjectType: data.TokenType,
		Roles:       data.Roles,
		MFARequired: data.MFARequired,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:       id.String(),
			IssuedAt: jwt.NewNumericDate(now),
			Issuer:   a.config.JWT.Issuer,
			Audience: []string{tokens.JWTTokenAudience},
		},
	}

	var expires *time.Time

	switch data.TokenType {
	case domain.TokenTypeAccount:
		expires = new(now.Add(*data.Expires))
		claims.Device = *data.Device
		claims.Subject = strconv.FormatUint(*data.AccountID, 10)
		claims.ExpiresAt = jwt.NewNumericDate(*expires)

	case domain.TokenTypeService:
		claims.Subject = *data.ServiceID
	default:
		return nil, tokens.ErrInvalidToken
	}

	// Create token
	t := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)

	// Create signed token string
	token, err := t.SignedString(key)
	if err != nil {
		return nil, fmt.Errorf("sign: %w", err)
	}

	return &tokens.IssueTokenResult{
		Secret: token,
		Token: domain.Token{
			ID:          id,
			TokenType:   data.TokenType,
			AccountID:   data.AccountID,
			ServiceID:   data.ServiceID,
			Device:      data.Device,
			Expires:     expires,
			Roles:       data.Roles,
			MFARequired: data.MFARequired,
			Issued:      now,
			Issuer:      a.config.JWT.Issuer,
			Audience:    []string{tokens.JWTTokenAudience},
		},
	}, nil
}

// parseToken parses and validates a JWT.
func (a *adapter) parseToken(
	ctx context.Context,
	token string,
	key ed25519.PublicKey,
) (*domain.Token, error) {
	item, err := a.validator.ParseToken(
		ctx,
		&validator.ParseTokenData{
			Token:     token,
			PublicKey: key,
			Issuer:    a.config.JWT.Issuer,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("parse token: %w", err)
	}

	return &domain.Token{
		ID:          item.ID,
		TokenType:   item.TokenType,
		AccountID:   item.AccountID,
		ServiceID:   item.ServiceID,
		Device:      item.Device,
		Expires:     item.Expires,
		Roles:       item.Roles,
		MFARequired: item.MFARequired,
		Issued:      item.Issued,
		Issuer:      item.Issuer,
		Audience:    item.Audience,
	}, nil
}
