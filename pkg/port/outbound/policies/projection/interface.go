// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package projection

import (
	"context"

	"go.microcore.dev/auth-service/pkg/domain"
)

type (
	// Projection defines the policies projection contract.
	Projection interface {
		// Build rebuilds the projection snapshot from the source of truth.
		Build(ctx context.Context) error

		// Snapshot returns the current compiled projection snapshot.
		Snapshot() (map[string]*Policy, error)
	}

	// Policy defines the authorization requirements for an operation.
	Policy struct {
		Access     domain.PolicyAccess
		RequireMFA domain.PolicyRequireMFA
		TokenType  domain.PolicyTokenType
	}
)
