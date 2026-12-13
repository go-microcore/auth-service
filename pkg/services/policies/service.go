// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package policies

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/google/uuid"
	authcommonv1 "go.microcore.dev/auth-contract/gen/microcore/auth/common/v1"
	"go.microcore.dev/auth-service/pkg/domain"
	"go.microcore.dev/auth-service/pkg/port/inbound/policies"
	"go.microcore.dev/auth-service/pkg/port/outbound/policies/projection"
	"go.microcore.dev/auth-service/pkg/port/outbound/policies/repository"
	"go.microcore.dev/auth-service/pkg/port/outbound/policies/sync"
	controllercommonv1 "go.microcore.dev/controller-contract/gen/microcore/controller/common/v1"
	"go.microcore.dev/runtime/messaging"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

type (
	// ServiceConfig provides policies service configuration.
	ServiceConfig struct {
		Logger           *slog.Logger
		Repository       repository.Repository
		Projection       projection.Projection
		Sync             sync.Sync
		MessagingManager messaging.Manager
	}

	service struct {
		logger           *slog.Logger
		repository       repository.Repository
		projection       projection.Projection
		sync             sync.Sync
		messagingManager messaging.Manager
	}
)

const (
	pubPoliciesUpdateMsg  = "pub policies update"
	syncPoliciesUpdateMsg = "sync policies update"
)

// NewService creates a new instance of the service.
func NewService(config *ServiceConfig) policies.Policies {
	return &service{
		logger:           config.Logger,
		repository:       config.Repository,
		projection:       config.Projection,
		sync:             config.Sync,
		messagingManager: config.MessagingManager,
	}
}

// CreatePolicy creates a new policy.
func (s *service) CreatePolicy(
	ctx context.Context,
	data policies.CreatePolicyData,
) (*domain.Policy, error) {
	// Create policy
	policy, err := s.repository.CreatePolicy(
		ctx,
		repository.CreatePolicyData{
			Service:    data.Service,
			Namespace:  data.Namespace,
			Resource:   data.Resource,
			Action:     data.Action,
			Access:     data.Access,
			RequireMFA: data.RequireMFA,
			TokenType:  data.TokenType,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create: %w", err)
	}

	// Publish policies update
	s.pubPoliciesUpdate(ctx, sync.PolicyCreated)

	return policy, nil
}

// UpdatePolicy updates policy for the given policy ID.
func (s *service) UpdatePolicy(
	ctx context.Context,
	id uuid.UUID,
	data policies.UpdatePolicyData,
) error {
	// Update policy
	if err := s.repository.UpdatePolicy(
		ctx,
		id,
		repository.UpdatePolicyData{
			Service:    data.Service,
			Namespace:  data.Namespace,
			Resource:   data.Resource,
			Action:     data.Action,
			Access:     data.Access,
			RequireMFA: data.RequireMFA,
			TokenType:  data.TokenType,
		},
	); err != nil {
		return fmt.Errorf("update: %w", err)
	}

	// Publish policies update
	s.pubPoliciesUpdate(ctx, sync.PolicyUpdated)

	return nil
}

// SearchPolicies returns policies matching the provided filters.
func (s *service) SearchPolicies(
	ctx context.Context,
	data policies.SearchPoliciesData,
) (*policies.SearchPoliciesResult, error) {
	// Search policies
	res, err := s.repository.SearchPolicies(
		ctx,
		repository.SearchPoliciesData{
			Filter:     repository.SearchPoliciesFilterData(data.Filter),
			Pagination: repository.SearchPoliciesPaginationData(data.Pagination),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}

	return &policies.SearchPoliciesResult{
		Items:      res.Items,
		Page:       res.Page,
		Limit:      res.Limit,
		SortBy:     res.SortBy,
		Descending: res.Descending,
		Total:      res.Total,
	}, nil
}

// DeletePolicy removes the policy by ID.
func (s *service) DeletePolicy(
	ctx context.Context,
	id uuid.UUID,
) error {
	// Delete policy
	if err := s.repository.DeletePolicy(
		ctx,
		id,
	); err != nil {
		return fmt.Errorf("delete: %w", err)
	}

	// Publish policies update
	s.pubPoliciesUpdate(ctx, sync.PolicyDeleted)

	return nil
}

func (s *service) AuthorizePolicies(
	ctx context.Context,
	data policies.AuthorizePoliciesData,
) (*policies.AuthorizePoliciesResult, error) {
	// Validate
	if strings.TrimSpace(data.Service) == "" {
		return nil, policies.ErrAuthorizePoliciesInvalidService
	}

	if strings.TrimSpace(data.Namespace) == "" {
		return nil, policies.ErrAuthorizePoliciesInvalidNamespace
	}

	if strings.TrimSpace(data.Resource) == "" {
		return nil, policies.ErrAuthorizePoliciesInvalidResource
	}

	if strings.TrimSpace(data.Action) == "" {
		return nil, policies.ErrAuthorizePoliciesInvalidAction
	}

	// Get snapshot
	snapshot, err := s.projection.Snapshot()
	if err != nil {
		return nil, fmt.Errorf("get snapshot: %w", err)
	}

	// Get policy
	policy, ok := snapshot[data.Service+data.Namespace+data.Resource+data.Action]
	if !ok {
		return nil, nil
	}

	return &policies.AuthorizePoliciesResult{
		Access:     policy.Access,
		RequireMFA: policy.RequireMFA,
		TokenType:  policy.TokenType,
	}, nil
}

// ParsePolicies extracts and validates authorization policies from protobuf service and method descriptors.
func (s *service) ParsePolicies(
	service string,
	descriptors []*descriptorpb.FileDescriptorProto,
) ([]policies.CreatePolicyData, error) {
	extractServiceNamespaceOption := func(opts *descriptorpb.ServiceOptions) (string, error) {
		if !proto.HasExtension(opts, controllercommonv1.E_Namespace) {
			return "", errors.New("namespace option is not defined")
		}

		ext := proto.GetExtension(opts, controllercommonv1.E_Namespace)

		val, ok := ext.(string)
		if !ok {
			return "", fmt.Errorf("namespace option has unexpected type %T", ext)
		}

		if strings.TrimSpace(val) == "" {
			return "", errors.New("namespace option is empty")
		}

		return val, nil
	}

	extractMethodResourceOption := func(opts *descriptorpb.MethodOptions) (string, error) {
		if !proto.HasExtension(opts, controllercommonv1.E_Resource) {
			return "", errors.New("resource option is not defined")
		}

		ext := proto.GetExtension(opts, controllercommonv1.E_Resource)

		val, ok := ext.(string)
		if !ok {
			return "", fmt.Errorf("resource option has unexpected type %T", ext)
		}

		if strings.TrimSpace(val) == "" {
			return "", errors.New("resource option is empty")
		}

		return val, nil
	}

	extractMethodActionOption := func(opts *descriptorpb.MethodOptions) (string, error) {
		if !proto.HasExtension(opts, controllercommonv1.E_Action) {
			return "", errors.New("action option is not defined")
		}

		ext := proto.GetExtension(opts, controllercommonv1.E_Action)

		val, ok := ext.(string)
		if !ok {
			return "", fmt.Errorf("action option has unexpected type %T", ext)
		}

		if strings.TrimSpace(val) == "" {
			return "", errors.New("action option is empty")
		}

		return val, nil
	}

	extractMethodPolicyOption := func(opts *descriptorpb.MethodOptions) (*authcommonv1.Policy, error) {
		if !proto.HasExtension(opts, authcommonv1.E_Policy) {
			return nil, errors.New("policy option is not defined")
		}

		ext := proto.GetExtension(opts, authcommonv1.E_Policy)

		policy, ok := ext.(*authcommonv1.Policy)
		if !ok {
			return nil, fmt.Errorf("policy option has unexpected type %T", ext)
		}

		return policy, nil
	}

	validatePolicy := func(policy *authcommonv1.Policy) error {
		if policy == nil {
			return errors.New("policy is not defined")
		}

		switch policy.GetAccess() {
		case authcommonv1.PolicyAccess_POLICY_ACCESS_PUBLIC:
			if policy.GetRequireMfa() != authcommonv1.PolicyRequireMfa_POLICY_REQUIRE_MFA_UNSPECIFIED {
				return errors.New("require_mfa must not be set for public method")
			}

			if policy.GetTokenType() != authcommonv1.PolicyTokenType_POLICY_TOKEN_TYPE_UNSPECIFIED {
				return errors.New("token_type must not be set for public method")
			}

			return nil

		case authcommonv1.PolicyAccess_POLICY_ACCESS_PROTECTED:
			if policy.GetRequireMfa() == authcommonv1.PolicyRequireMfa_POLICY_REQUIRE_MFA_UNSPECIFIED {
				return errors.New("require_mfa is required for protected method")
			}

			if policy.GetTokenType() == authcommonv1.PolicyTokenType_POLICY_TOKEN_TYPE_UNSPECIFIED {
				return errors.New("token_type is required for protected method")
			}

			return nil

		case authcommonv1.PolicyAccess_POLICY_ACCESS_UNSPECIFIED:
			return errors.New("policy access unspecified")

		default:
			return fmt.Errorf("unsupported policy access %v", policy.GetAccess())
		}
	}

	var methods []policies.CreatePolicyData

	for _, file := range descriptors {
		for _, srvc := range file.GetService() {
			serviceName := srvc.GetName()

			// Get service options
			opts := srvc.GetOptions()
			if opts == nil {
				return nil, fmt.Errorf("get service options: %s", serviceName)
			}

			// Get service namespace
			namespace, err := extractServiceNamespaceOption(opts)
			if err != nil {
				return nil, fmt.Errorf("%s: extract service namespace option: %w", serviceName, err)
			}

			for _, method := range srvc.GetMethod() {
				fullMethod := fmt.Sprintf(
					"/%s.%s/%s",
					file.GetPackage(),
					serviceName,
					method.GetName(),
				)

				// Get method options
				opts := method.GetOptions()
				if opts == nil {
					return nil, fmt.Errorf("get method options: %s", fullMethod)
				}

				// Get method resource
				resource, err := extractMethodResourceOption(opts)
				if err != nil {
					return nil, fmt.Errorf("%s: extract method resource option: %w", fullMethod, err)
				}

				// Get method action
				action, err := extractMethodActionOption(opts)
				if err != nil {
					return nil, fmt.Errorf("%s: extract method action option: %w", fullMethod, err)
				}

				// Get method policy
				policy, err := extractMethodPolicyOption(opts)
				if err != nil {
					return nil, fmt.Errorf("%s: extract method policy option: %w", fullMethod, err)
				}

				// Validate policy
				if err := validatePolicy(policy); err != nil {
					return nil, fmt.Errorf("%s: validate policy: %w", fullMethod, err)
				}

				methods = append(
					methods,
					policies.CreatePolicyData{
						Service:    service,
						Namespace:  namespace,
						Resource:   resource,
						Action:     action,
						Access:     domain.PolicyAccess(policy.GetAccess().String()),
						RequireMFA: domain.PolicyRequireMFA(policy.GetRequireMfa().String()),
						TokenType:  domain.PolicyTokenType(policy.GetTokenType().String()),
					},
				)
			}
		}
	}

	return methods, nil
}

func (s *service) pubPoliciesUpdate(
	ctx context.Context,
	event sync.PoliciesUpdateEvent,
) {
	if s.messagingManager == nil {
		return
	}

	if err := s.messagingManager.Publish(
		ctx,
		"auth:sync",
		messaging.Message{
			Descriptor: messaging.Descriptor{
				Namespace: "Authorizer",
				Resource:  "Policies",
				Action:    "Sync",
			},
			Headers: messaging.Headers{},
			Body:    nil,
		},
	); err != nil {
		s.logger.ErrorContext(
			ctx,
			syncPoliciesUpdateMsg,
			slog.Any("error", err),
			slog.Any("event", event),
		)
	}

	if err := s.sync.PubPoliciesUpdate(ctx, event); err != nil {
		s.logger.ErrorContext(
			ctx,
			pubPoliciesUpdateMsg,
			slog.Any("error", err),
			slog.Any("event", event),
		)
	}
}
