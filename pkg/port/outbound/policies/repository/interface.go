// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"context"

	"github.com/google/uuid"
	"go.microcore.dev/auth-service/pkg/domain"
)

type (
	// Repository defines the policies repository contract.
	Repository interface {
		CreatePolicy(
			ctx context.Context,
			data CreatePolicyData,
		) (*domain.Policy, error)

		SearchPolicies(
			ctx context.Context,
			data SearchPoliciesData,
		) (*SearchPoliciesResult, error)

		GetPolicy(
			ctx context.Context,
			id uuid.UUID,
		) (*domain.Policy, error)

		UpdatePolicy(
			ctx context.Context,
			id uuid.UUID,
			data UpdatePolicyData,
		) error

		DeletePolicy(
			ctx context.Context,
			id uuid.UUID,
		) error
	}
)
