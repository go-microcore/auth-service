// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package tokens

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/google/uuid"
	"go.microcore.dev/auth-service/pkg/domain"
	"go.microcore.dev/auth-service/pkg/port/inbound/tokens"
	sessionsrepo "go.microcore.dev/auth-service/pkg/port/outbound/sessions/repository"
	tokensport "go.microcore.dev/auth-service/pkg/port/outbound/tokens"
	"go.microcore.dev/auth-service/pkg/port/outbound/tokens/repository"
	"go.microcore.dev/runtime/messaging"
)

type (
	// ServiceConfig provides tokens service configuration.
	ServiceConfig struct {
		Config             *Config
		Logger             *slog.Logger
		Tokens             tokensport.Tokens
		Repository         repository.Repository
		SessionsRepository sessionsrepo.Repository
		MessagingManager   messaging.Manager
	}

	service struct {
		config             *Config
		logger             *slog.Logger
		tokens             tokensport.Tokens
		repository         repository.Repository
		sessionsRepository sessionsrepo.Repository
		messagingManager   messaging.Manager
	}
)

const (
	syncTokensUpdateMsg = "sync tokens update"
)

// NewService creates a new instance of the service.
func NewService(config *ServiceConfig) tokens.Tokens {
	return &service{
		config:             config.Config,
		logger:             config.Logger,
		tokens:             config.Tokens,
		repository:         config.Repository,
		sessionsRepository: config.SessionsRepository,
		messagingManager:   config.MessagingManager,
	}
}

// Tokens

// IssueTokens issues JWT tokens.
func (s *service) IssueTokens(
	ctx context.Context,
	data tokens.IssueTokensData,
) (*tokens.IssueTokensResult, error) {
	// Validate
	if data.AccountID == 0 {
		return nil, tokens.ErrInvalidAccountID
	}

	if len(data.Roles) == 0 {
		return nil, tokens.ErrInvalidRoles
	}

	if strings.TrimSpace(data.Device) == "" {
		return nil, tokens.ErrInvalidDevice
	}

	// Issue access token
	access, err := s.tokens.IssueAccessToken(
		ctx,
		tokensport.IssueTokenData{
			TokenType:   domain.TokenTypeAccount,
			AccountID:   &data.AccountID,
			ServiceID:   nil,
			Device:      &data.Device,
			Expires:     &s.config.JWT.AccessTTL,
			Roles:       data.Roles,
			MFARequired: data.MFARequired,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("issue access token: %w", err)
	}

	// Issue refresh token
	refresh, err := s.tokens.IssueRefreshToken(
		ctx,
		tokensport.IssueTokenData{
			TokenType:   domain.TokenTypeAccount,
			AccountID:   &data.AccountID,
			ServiceID:   nil,
			Device:      &data.Device,
			Expires:     &s.config.JWT.RefreshTTL,
			Roles:       data.Roles,
			MFARequired: data.MFARequired,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("issue refresh token: %w", err)
	}

	// Upsert session
	newDevice, err := s.sessionsRepository.UpsertSession(
		ctx,
		sessionsrepo.UpsertSessionData{
			JTI:       refresh.Token.ID.String(),
			AccountID: data.AccountID,
			Device:    data.Device,
			Expire:    s.config.JWT.RefreshTTL,
			Metadata:  data.Metadata,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("upsert session: %w", err)
	}

	// Return tokens
	return &tokens.IssueTokensResult{
		Access:      access.Secret,
		Refresh:     refresh.Secret,
		MFARequired: data.MFARequired,
		NewDevice:   newDevice,
	}, nil
}

// TokenRenew renews JWT tokens based on a refresh token.
func (s *service) RenewTokens(
	ctx context.Context,
	refreshToken string,
) (*tokens.RenewTokensResult, error) {
	// Validate
	if strings.TrimSpace(refreshToken) == "" {
		return nil, tokens.ErrInvalidRefreshToken
	}

	// Parse target refresh token
	token, err := s.tokens.ParseRefreshToken(
		ctx,
		refreshToken,
	)
	if err != nil {
		return nil, fmt.Errorf("parse target refresh token: %w", err)
	}

	// Get session
	session, err := s.sessionsRepository.GetSession(
		ctx,
		*token.AccountID,
		*token.Device,
	)
	if err != nil && !errors.Is(err, sessionsrepo.ErrSessionNotFound) {
		return nil, fmt.Errorf("get session: %w", err)
	}

	// Check session exist
	if session == nil {
		return nil, tokens.ErrRefreshTokenAlreadyUsed
	}

	// Check refresh token jti
	if session.JTI != token.ID.String() {
		return nil, tokens.ErrRefreshTokenAlreadyUsed
	}

	// Issue access token
	access, err := s.tokens.IssueAccessToken(
		ctx,
		tokensport.IssueTokenData{
			TokenType:   domain.TokenTypeAccount,
			AccountID:   token.AccountID,
			ServiceID:   nil,
			Device:      token.Device,
			Expires:     &s.config.JWT.AccessTTL,
			Roles:       token.Roles,
			MFARequired: token.MFARequired,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("issue access token: %w", err)
	}

	// Issue refresh token
	refresh, err := s.tokens.IssueRefreshToken(
		ctx,
		tokensport.IssueTokenData{
			TokenType:   domain.TokenTypeAccount,
			AccountID:   token.AccountID,
			ServiceID:   nil,
			Device:      token.Device,
			Expires:     &s.config.JWT.RefreshTTL,
			Roles:       token.Roles,
			MFARequired: token.MFARequired,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("issue refresh token: %w", err)
	}

	// Refresh session
	if err := s.sessionsRepository.RefreshSession(
		ctx,
		*token.AccountID,
		*token.Device,
		refresh.Token.ID.String(),
		s.config.JWT.RefreshTTL,
	); err != nil {
		return nil, fmt.Errorf("refresh session: %w", err)
	}

	// Return tokens and MFA flag
	return &tokens.RenewTokensResult{
		Access:      access.Secret,
		Refresh:     refresh.Secret,
		MFARequired: token.MFARequired,
	}, nil
}

// ParseToken validates an token.
func (s *service) ParseToken(
	ctx context.Context,
	token string,
) (*domain.Token, error) {
	// Validate
	if strings.TrimSpace(token) == "" {
		return nil, tokens.ErrInvalidToken
	}

	// Parse and validate token
	res, err := s.tokens.ParseAccessToken(ctx, token)
	if err != nil {
		return nil, fmt.Errorf("parse access token: %w", err)
	}

	return res, nil
}

// Service tokens

// IssueServiceToken creates a service access token.
func (s *service) IssueServiceToken(
	ctx context.Context,
	data tokens.IssueServiceTokenData,
) (*tokens.IssueServiceTokenResult, error) {
	// Validate
	if strings.TrimSpace(data.Name) == "" {
		return nil, tokens.ErrInvalidName
	}

	if len(data.Roles) == 0 {
		return nil, tokens.ErrInvalidRoles
	}

	if strings.TrimSpace(data.Description) == "" {
		return nil, tokens.ErrInvalidDescription
	}

	// Issue access token
	access, err := s.tokens.IssueAccessToken(
		ctx,
		tokensport.IssueTokenData{
			TokenType:   domain.TokenTypeService,
			AccountID:   nil,
			ServiceID:   &data.Name,
			Device:      nil,
			Expires:     nil,
			Roles:       data.Roles,
			MFARequired: false,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("issue access token: %w", err)
	}

	// Create service token
	token, err := s.repository.CreateServiceToken(
		ctx,
		repository.CreateServiceTokenData{
			ID:          access.Token.ID,
			Name:        data.Name,
			Roles:       data.Roles,
			Description: data.Description,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create service token: %w", err)
	}

	// Publish tokens update
	s.pubTokensUpdate(ctx, tokens.TokenCreated)

	return &tokens.IssueServiceTokenResult{
		Secret: access.Secret,
		Token:  *token,
	}, nil
}

// SearchServiceTokens searches service access tokens.
func (s *service) SearchServiceTokens(
	ctx context.Context,
	data tokens.SearchServiceTokenData,
) (*tokens.SearchServiceTokenResult, error) {
	// Get tokens
	items, err := s.repository.SearchServiceTokens(
		ctx,
		repository.SearchServiceTokensData(data),
	)
	if err != nil {
		return nil, fmt.Errorf("search service tokens: %w", err)
	}

	return &tokens.SearchServiceTokenResult{
		Tokens: items,
	}, nil
}

// DeleteServiceToken deletes a service access token by ID.
func (s *service) DeleteServiceToken(
	ctx context.Context,
	id uuid.UUID,
) error {
	// Delete token
	if err := s.repository.DeleteServiceToken(ctx, id); err != nil {
		return fmt.Errorf("delete service token: %w", err)
	}

	// Publish tokens update
	s.pubTokensUpdate(ctx, tokens.TokenDeleted)

	return nil
}

func (s *service) pubTokensUpdate(
	ctx context.Context,
	event tokens.TokensUpdateEvent,
) {
	if s.messagingManager == nil {
		return
	}

	if err := s.messagingManager.Publish(
		ctx,
		"auth:sync",
		messaging.Message{
			Descriptor: messaging.Descriptor{
				Namespace: "Authorizer",
				Resource:  "Tokens",
				Action:    "Sync",
			},
			Headers: messaging.Headers{},
			Body:    nil,
		},
	); err != nil {
		s.logger.ErrorContext(
			ctx,
			syncTokensUpdateMsg,
			slog.Any("error", err),
			slog.Any("event", event),
		)
	}
}
