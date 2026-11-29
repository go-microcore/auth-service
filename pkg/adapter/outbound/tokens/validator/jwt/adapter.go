// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package jwt

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"go.microcore.dev/auth-service/pkg/domain"
	distributedcache "go.microcore.dev/auth-service/pkg/port/outbound/tokens/cache/distributed"
	localcache "go.microcore.dev/auth-service/pkg/port/outbound/tokens/cache/local"
	"go.microcore.dev/auth-service/pkg/port/outbound/tokens/projection"
	"go.microcore.dev/auth-service/pkg/port/outbound/tokens/validator"
)

type (
	// AdapterConfig provides service tokens repository adapter configuration.
	AdapterConfig struct {
		Config     *Config
		Logger     *slog.Logger
		LocalCache localcache.Local
		DistrCache distributedcache.Distributed
		Projection projection.Projection
	}

	adapter struct {
		config     *Config
		logger     *slog.Logger
		localCache localcache.Local
		distrCache distributedcache.Distributed
		projection projection.Projection
	}
)

const (
	// JWTTokenAudience is the JWT audience claim used for tokens in the auth service.
	JWTTokenAudience = "auth-service"
	// JWTLeeway is the duration used to account for clock skew during token validation.
	JWTLeeway = 5 * time.Second
)

// NewAdapter creates a new instance of the adapter.
func NewAdapter(config *AdapterConfig) (validator.Validator, error) {
	// Validate
	if config == nil {
		return nil, errors.New("config is nil")
	}

	if config.Config == nil {
		return nil, errors.New("tokens config is nil")
	}

	if config.LocalCache == nil {
		return nil, errors.New("tokens local cache is nil")
	}

	if config.DistrCache == nil {
		return nil, errors.New("tokens distributed cache is nil")
	}

	if config.Projection == nil {
		return nil, errors.New("tokens projection is nil")
	}

	if config.Config.Cache.ServiceTokenTTL <= 0 {
		return nil, errors.New("service token cache TTL must be positive")
	}

	return &adapter{
		config:     config.Config,
		logger:     config.Logger,
		localCache: config.LocalCache,
		distrCache: config.DistrCache,
		projection: config.Projection,
	}, nil
}

// ParseToken parses and validates a JWT tokens.
//
//nolint:nestif // Need ref
func (a *adapter) ParseToken(
	ctx context.Context,
	data *validator.ParseTokenData,
) (*validator.Token, error) {
	sum := sha256.Sum256([]byte(data.Token))
	tokenChecksum := hex.EncodeToString(sum[:])
	tokenKey := "auth:tokens:" + tokenChecksum
	tokenTTL := a.config.Cache.ServiceTokenTTL // default for service tokens

	// Get local cache
	if res, ok := a.localCache.Get(tokenKey); ok {
		if token, ok := res.(*validator.Token); ok && token != nil {
			return token, nil
		}
	}

	// Get token from distributed cache
	if d, err := a.distrCache.GetToken(ctx, tokenKey); err == nil {
		var item validator.Token

		if err := json.Unmarshal(d, &item); err == nil {
			if item.Expires != nil {
				tokenTTL = time.Until(*item.Expires)
			}

			if tokenTTL <= 0 {
				return nil, validator.ErrInvalidToken
			}

			// Set token to local cache
			a.localCache.Set(tokenKey, &item, tokenTTL)

			return &item, nil
		}
	}

	// Creating a parser with options
	parser := jwt.NewParser(
		// Allow only EdDSA signatures and reject all other algorithms.
		jwt.WithValidMethods([]string{jwt.SigningMethodEdDSA.Alg()}),
		// In many distributed systems, clocks may differ slightly between services (for example,
		// the client and server might have a small time difference). To avoid issues caused by
		// this, we add a leeway (a time buffer).
		jwt.WithLeeway(JWTLeeway),
		jwt.WithIssuer(data.Issuer),
		jwt.WithAudience(JWTTokenAudience),
		jwt.WithIssuedAt(),
	)

	// Create token claims
	claims := &validator.JwtTokenClaims{}

	// Parsing the token with custom claims
	jwtToken, err := parser.ParseWithClaims(
		data.Token,
		claims,
		func(_ *jwt.Token) (any, error) {
			return data.PublicKey, nil
		},
	)
	if err != nil || !jwtToken.Valid {
		return nil, validator.ErrInvalidToken
	}

	var (
		accountID *uint64
		serviceID *string
		expires   *time.Time
		device    *string
	)

	if claims.Subject == "" {
		return nil, validator.ErrInvalidToken
	}

	// Validate by token type
	switch claims.SubjectType {
	case domain.TokenTypeAccount:
		if claims.ExpiresAt == nil {
			return nil, validator.ErrInvalidToken
		}

		tokenTTL = time.Until(claims.ExpiresAt.Time)
		if tokenTTL <= 0 {
			return nil, validator.ErrInvalidToken
		}

		// Parsing the Subject into a uint account id
		aid, err := strconv.ParseUint(claims.Subject, 10, 64)
		if err != nil {
			return nil, validator.ErrInvalidToken
		}

		accountID = &aid
		expires = &claims.ExpiresAt.Time
		device = &claims.Device

	case domain.TokenTypeService:
		if claims.ExpiresAt != nil {
			return nil, validator.ErrInvalidToken
		}

		exist, err := a.projection.ExistServiceToken(
			ctx,
			uuid.MustParse(claims.ID),
		)
		if err != nil {
			return nil, fmt.Errorf("get service token: %w", err)
		}

		if !exist {
			return nil, validator.ErrInvalidToken
		}

		serviceID = &claims.Subject

	default:
		return nil, validator.ErrInvalidToken
	}

	// Make res
	res := &validator.Token{
		ID:          uuid.MustParse(claims.ID),
		TokenType:   claims.SubjectType,
		AccountID:   accountID,
		ServiceID:   serviceID,
		Device:      device,
		Expires:     expires,
		Roles:       claims.Roles,
		MFARequired: claims.MFARequired,
		Issued:      claims.IssuedAt.Time,
		Issuer:      claims.Issuer,
		Audience:    claims.Audience,
	}

	// Set token to local cache
	a.localCache.Set(tokenKey, res, tokenTTL)

	// Set token to distributed cache
	tokenBytes, err := json.Marshal(res)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := a.distrCache.SetToken(
		ctx,
		tokenKey,
		tokenBytes,
		tokenTTL,
	); err != nil {
		return nil, fmt.Errorf("set token to distributed cache: %w", err)
	}

	return res, nil
}
