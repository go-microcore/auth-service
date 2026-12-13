// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package tokens

import (
	"crypto/ed25519"
	"errors"
	"fmt"

	"go.microcore.dev/runtime/config/env"
	"go.microcore.dev/runtime/shutdown"
)

const (
	// DefaultJWTIssuer specifies the default issuer for JWT tokens.
	DefaultJWTIssuer = "Microcore"
)

var (
	// ErrJWTAccessPrivateKey signals that the access JWT private key is invalid.
	ErrJWTAccessPrivateKey = errors.New("invalid jwt access private key")

	// ErrJWTAccessPublicKey signals that the access JWT public key is invalid.
	ErrJWTAccessPublicKey = errors.New("invalid jwt access public key")

	// ErrJWTRefreshPrivateKey signals that the refresh JWT private key is invalid.
	ErrJWTRefreshPrivateKey = errors.New("invalid jwt refresh private key")

	// ErrJWTRefreshPublicKey signals that the refresh JWT public key is invalid.
	ErrJWTRefreshPublicKey = errors.New("invalid jwt refresh public key")
)

type (
	// Config defines auth configuration.
	Config struct {
		JWT *ConfigJWT
	}

	// ConfigJWT defines jwt configuration.
	ConfigJWT struct {
		AccessPrivateKey  ed25519.PrivateKey // JWT access private key
		AccessPublicKey   ed25519.PublicKey  // JWT access public key
		RefreshPrivateKey ed25519.PrivateKey // JWT refresh private key
		RefreshPublicKey  ed25519.PublicKey  // JWT refresh public key
		Issuer            string             // JWT issuer
	}
)

// NewConfig creates and validates auth configuration.
//
//nolint:funlen // intentionally long: sets all default HTTP server settings
func NewConfig() (*Config, error) {
	config := &Config{
		JWT: &ConfigJWT{
			AccessPrivateKey:  ed25519.PrivateKey{},
			AccessPublicKey:   ed25519.PublicKey{},
			RefreshPrivateKey: ed25519.PrivateKey{},
			RefreshPublicKey:  ed25519.PublicKey{},
			Issuer: env.StrDefault(
				"AUTH_JWT_ISSUER",
				DefaultJWTIssuer,
			),
		},
	}

	// JWT

	if key, err := env.BytesB64("AUTH_JWT_ACCESS_PRIVATE_KEY"); err != nil {
		return nil, newConfigError(err)
	} else {
		config.JWT.AccessPrivateKey = ed25519.PrivateKey(key)
	}

	if len(config.JWT.AccessPrivateKey) != ed25519.PrivateKeySize {
		return nil, newConfigError(
			fmt.Errorf(
				"%w: must be at %d bytes",
				ErrJWTAccessPrivateKey,
				ed25519.PrivateKeySize,
			),
		)
	}

	if key, err := env.BytesB64("AUTH_JWT_ACCESS_PUBLIC_KEY"); err != nil {
		return nil, newConfigError(err)
	} else {
		config.JWT.AccessPublicKey = ed25519.PublicKey(key)
	}

	if len(config.JWT.AccessPublicKey) != ed25519.PublicKeySize {
		return nil, newConfigError(
			fmt.Errorf(
				"%w: must be at %d bytes",
				ErrJWTAccessPublicKey,
				ed25519.PublicKeySize,
			),
		)
	}

	if key, err := env.BytesB64("AUTH_JWT_REFRESH_PRIVATE_KEY"); err != nil {
		return nil, newConfigError(err)
	} else {
		config.JWT.RefreshPrivateKey = ed25519.PrivateKey(key)
	}

	if len(config.JWT.RefreshPrivateKey) != ed25519.PrivateKeySize {
		return nil, newConfigError(
			fmt.Errorf(
				"%w: must be at %d bytes",
				ErrJWTRefreshPrivateKey,
				ed25519.PrivateKeySize,
			),
		)
	}

	if key, err := env.BytesB64("AUTH_JWT_REFRESH_PUBLIC_KEY"); err != nil {
		return nil, newConfigError(err)
	} else {
		config.JWT.RefreshPublicKey = ed25519.PublicKey(key)
	}

	if len(config.JWT.RefreshPublicKey) != ed25519.PublicKeySize {
		return nil, newConfigError(
			fmt.Errorf(
				"%w: must be at %d bytes",
				ErrJWTRefreshPublicKey,
				ed25519.PublicKeySize,
			),
		)
	}

	return config, nil
}

// newConfigError wraps a configuration error as a shutdown exit reason.
func newConfigError(err error) error {
	return shutdown.NewExitReason(
		shutdown.ExitConfigError,
		err,
	)
}
