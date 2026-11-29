// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package projection

import (
	"context"
	"fmt"
	"log/slog"
	"sync/atomic"

	"go.microcore.dev/auth-service/pkg/port/outbound/policies/projection"
	"go.microcore.dev/auth-service/pkg/port/outbound/policies/repository"
)

type (
	// AdapterConfig provides policies projection adapter configuration.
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

// Build loads all policies from the database, compiles them
// into a fast in-memory format, and updates the atomic in-memory cache. This function
// ensures that the policies cache always contains up-to-date policies for fast authorization
// checks.
func (a *adapter) Build(
	ctx context.Context,
) error {
	const limit uint32 = 100

	snapshot := make(map[string]*projection.Policy)

	var page uint32 = 1

	for {
		result, err := a.repository.SearchPolicies(
			ctx,
			repository.SearchPoliciesData{
				Filter: repository.SearchPoliciesFilterData{},
				Pagination: repository.SearchPoliciesPaginationData{
					Page:  page,
					Limit: limit,
				},
			},
		)
		if err != nil {
			return fmt.Errorf("search policies (page %d): %w", page, err)
		}

		for _, p := range result.Items {
			snapshot[p.Service+p.Namespace+p.Resource+p.Action] = &projection.Policy{
				Access:     p.Access,
				RequireMFA: p.RequireMFA,
				TokenType:  p.TokenType,
			}
		}

		if uint64(page)*uint64(limit) >= result.Total {
			break
		}

		page++
	}

	// Store compiled snapshot
	a.snapshot.Store(snapshot)

	a.logger.DebugContext(
		ctx,
		"build complete",
		slog.Int("policies", len(snapshot)),
	)

	return nil
}

// Snapshot returns the current compiled projection snapshot.
func (a *adapter) Snapshot() (map[string]*projection.Policy, error) {
	snapshot, ok := a.snapshot.Load().(map[string]*projection.Policy)
	if !ok {
		return nil, projection.ErrSnapshotNotReady
	}

	return snapshot, nil
}
