// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package tokens_test

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.microcore.dev/auth-service/pkg/services/tokens"
)

func TestNewConfig(t *testing.T) {
	t.Setenv("AUTH_JWT_ACCESS_TTL", "30m")
	t.Setenv("AUTH_JWT_REFRESH_TTL", "1h")

	jwtAccessTTL, err := time.ParseDuration(os.Getenv("AUTH_JWT_ACCESS_TTL"))
	require.NoError(t, err)

	jwtRefreshTTL, err := time.ParseDuration(os.Getenv("AUTH_JWT_REFRESH_TTL"))
	require.NoError(t, err)

	cfg := tokens.NewConfig()

	require.Equal(t, jwtAccessTTL, cfg.JWT.AccessTTL)
	require.Equal(t, jwtRefreshTTL, cfg.JWT.RefreshTTL)
}

//nolint:paralleltest // uses environment variables
func TestNewConfig_Default(t *testing.T) {
	cfg := tokens.NewConfig()

	require.Equal(t, tokens.DefaultJWTAccessTTL, cfg.JWT.AccessTTL)
	require.Equal(t, tokens.DefaultJWTRefreshTTL, cfg.JWT.RefreshTTL)
}
