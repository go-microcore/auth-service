// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package reconciler_test

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.microcore.dev/auth-service/pkg/adapter/outbound/policies/reconciler"
)

func TestNewConfig(t *testing.T) {
	t.Setenv("POLICIES_RECONCILER_INTERVAL", "2m")

	interval, err := time.ParseDuration(
		os.Getenv("POLICIES_RECONCILER_INTERVAL"),
	)
	require.NoError(t, err)

	cfg := reconciler.NewConfig()

	require.Equal(
		t,
		interval,
		cfg.Interval,
	)
}

//nolint:paralleltest // uses environment variables
func TestNewConfig_Default(t *testing.T) {
	cfg := reconciler.NewConfig()

	require.Equal(t,
		reconciler.DefaultInterval,
		cfg.Interval,
	)
}
