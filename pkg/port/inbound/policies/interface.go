// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package policies

import (
	"context"

	"github.com/google/uuid"
	"go.microcore.dev/auth-service/pkg/domain"
	"google.golang.org/protobuf/types/descriptorpb"
)

type (
	// Policies defines the policies service contract.
	Policies interface {
		CreatePolicy(
			ctx context.Context,
			data CreatePolicyData,
		) (*domain.Policy, error)

		UpdatePolicy(
			ctx context.Context,
			id uuid.UUID,
			data UpdatePolicyData,
		) error

		SearchPolicies(
			ctx context.Context,
			data SearchPoliciesData,
		) (*SearchPoliciesResult, error)

		DeletePolicy(
			ctx context.Context,
			id uuid.UUID,
		) error

		AuthorizePolicies(
			ctx context.Context,
			data AuthorizePoliciesData,
		) (*AuthorizePoliciesResult, error)

		ParsePolicies(
			service string,
			descriptors []*descriptorpb.FileDescriptorProto,
		) ([]CreatePolicyData, error)
	}
)
