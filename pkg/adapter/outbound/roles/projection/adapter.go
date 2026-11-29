// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package projection

import (
	"context"
	"fmt"
	"log/slog"
	"sync/atomic"

	"github.com/gobwas/glob"
	"go.microcore.dev/auth-service/pkg/port/outbound/roles/projection"
	"go.microcore.dev/auth-service/pkg/port/outbound/roles/repository"
)

type (
	// AdapterConfig provides roles projection adapter configuration.
	AdapterConfig struct {
		Logger     *slog.Logger
		Repository repository.Repository
	}

	adapter struct {
		logger     *slog.Logger
		repository repository.Repository
		snapshot   atomic.Value
	}
)

// NewAdapter creates a new instance of the adapter.
func NewAdapter(config *AdapterConfig) projection.Projection {
	return &adapter{
		logger:     config.Logger,
		repository: config.Repository,
		snapshot:   atomic.Value{},
	}
}

// Build loads all roles and rules from the database, compiles them
// into a fast in-memory format, and updates the atomic in-memory cache. This function
// ensures that the roles cache always contains up-to-date rules for fast authorization
// checks.
func (a *adapter) Build(
	ctx context.Context,
) error {
	// Load roles
	roles, err := a.repository.SearchRoles(
		ctx,
		repository.SearchRolesData{
			ID:        nil,
			Name:      nil,
			IsSystem:  nil,
			IsService: nil,
		},
	)
	if err != nil {
		return fmt.Errorf("search roles: %w", err)
	}

	// Build snapshot
	snapshot := make(map[string][]glob.Glob)

	for i := range roles {
		rules := make([]glob.Glob, len(roles[i].Rules))
		for j := range roles[i].Rules {
			rules[j] = glob.MustCompile(roles[i].Rules[j].Method())
		}

		snapshot[roles[i].ID] = rules
	}

	// Store compiled snapshot
	a.snapshot.Store(snapshot)

	a.logger.DebugContext(
		ctx,
		"build complete",
	)

	return nil
}

// Snapshot returns the current compiled projection snapshot.
func (a *adapter) Snapshot() (map[string][]glob.Glob, error) {
	snapshot, ok := a.snapshot.Load().(map[string][]glob.Glob)
	if !ok {
		return nil, projection.ErrSnapshotNotReady
	}

	return snapshot, nil
}
