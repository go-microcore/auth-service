// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package redis_test

import (
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	syncredis "go.microcore.dev/auth-service/pkg/adapter/outbound/policies/sync/redis"
)

func TestNewConfig(t *testing.T) {
	// Cache
	t.Setenv("POLICIES_SYNC_BACKOFF_INITIAL", "2s")
	t.Setenv("POLICIES_SYNC_BACKOFF_MAX", "20s")
	t.Setenv("POLICIES_SYNC_BACKOFF_MULTIPLIER", "3")

	backoffInitial, err := time.ParseDuration(
		os.Getenv("POLICIES_SYNC_BACKOFF_INITIAL"),
	)
	require.NoError(t, err)

	backoffMax, err := time.ParseDuration(
		os.Getenv("POLICIES_SYNC_BACKOFF_MAX"),
	)
	require.NoError(t, err)

	backoffMultiplier, err := strconv.ParseInt(
		os.Getenv("POLICIES_SYNC_BACKOFF_MULTIPLIER"),
		10, 64,
	)
	require.NoError(t, err)

	cfg := syncredis.NewConfig()

	require.Equal(
		t,
		backoffInitial,
		cfg.Backoff.Initial,
	)
	require.Equal(
		t,
		backoffMax,
		cfg.Backoff.Max,
	)
	require.Equal(
		t,
		backoffMultiplier,
		cfg.Backoff.Multiplier,
	)
}

//nolint:paralleltest // uses environment variables
func TestNewConfig_Default(t *testing.T) {
	cfg := syncredis.NewConfig()

	require.Equal(t,
		syncredis.DefaultBackoffInitial,
		cfg.Backoff.Initial,
	)
	require.Equal(t,
		syncredis.DefaultBackoffMax,
		cfg.Backoff.Max,
	)
	require.Equal(t,
		syncredis.DefaultBackoffMultiplier,
		cfg.Backoff.Multiplier,
	)
}
