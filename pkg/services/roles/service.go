// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package roles

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"go.microcore.dev/auth-service/pkg/domain"
	"go.microcore.dev/auth-service/pkg/port/inbound/roles"
	"go.microcore.dev/auth-service/pkg/port/outbound/roles/projection"
	"go.microcore.dev/auth-service/pkg/port/outbound/roles/repository"
	"go.microcore.dev/auth-service/pkg/port/outbound/roles/sync"
	"go.microcore.dev/runtime/messaging"
)

type (
	// ServiceConfig provides roles service configuration.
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
	pubRolesUpdateMsg  = "pub roles update"
	syncRolesUpdateMsg = "sync roles update"
)

// NewService creates a new instance of the service.
func NewService(config *ServiceConfig) roles.Roles {
	return &service{
		logger:           config.Logger,
		repository:       config.Repository,
		projection:       config.Projection,
		sync:             config.Sync,
		messagingManager: config.MessagingManager,
	}
}

// CreateRole creates a new role.
func (s *service) CreateRole(
	ctx context.Context,
	data roles.CreateRoleData,
) (*domain.Role, error) {
	// Validate
	if strings.TrimSpace(data.ID) == "" {
		return nil, roles.ErrRoleInvalidID
	}

	if strings.TrimSpace(data.Name) == "" {
		return nil, roles.ErrRoleInvalidName
	}

	if strings.TrimSpace(data.Description) == "" {
		return nil, roles.ErrRoleInvalidDescription
	}

	// Create role
	role, err := s.repository.CreateRole(
		ctx,
		repository.CreateRoleData(data),
	)
	if err != nil {
		return nil, fmt.Errorf("create role: %w", err)
	}

	// Publish roles update
	s.pubRolesUpdate(ctx, sync.RoleCreated)

	return role, nil
}

// SearchRoles returns roles matching the search criteria.
func (s *service) SearchRoles(
	ctx context.Context,
	data roles.SearchRolesData,
) (*roles.SearchRolesResult, error) {
	// Search roles
	items, err := s.repository.SearchRoles(
		ctx,
		repository.SearchRolesData(data),
	)
	if err != nil {
		return nil, fmt.Errorf("search roles: %w", err)
	}

	return &roles.SearchRolesResult{
		Roles: items,
	}, nil
}

// UpdateRole updates role data by ID.
func (s *service) UpdateRole(
	ctx context.Context,
	id string,
	data roles.UpdateRoleData,
) error {
	// Validation
	if data.ID != nil && strings.TrimSpace(*data.ID) == "" {
		return roles.ErrRoleInvalidID
	}

	if data.Name != nil && strings.TrimSpace(*data.Name) == "" {
		return roles.ErrRoleInvalidName
	}

	if data.Description != nil && strings.TrimSpace(*data.Description) == "" {
		return roles.ErrRoleInvalidDescription
	}

	// Update role
	if err := s.repository.UpdateRole(
		ctx,
		id,
		repository.UpdateRoleData(data),
	); err != nil {
		return fmt.Errorf("update role: %w", err)
	}

	// Publish roles update
	s.pubRolesUpdate(ctx, sync.RoleUpdated)

	return nil
}

// DeleteRole deletes a role by ID.
func (s *service) DeleteRole(
	ctx context.Context,
	id string,
) error {
	// Delete role
	if err := s.repository.DeleteRole(ctx, id); err != nil {
		return fmt.Errorf("delete role: %w", err)
	}

	// Publish roles update
	s.pubRolesUpdate(ctx, sync.RoleDeleted)

	return nil
}

// AuthorizeRoles checks authorization for given roles.
func (s *service) AuthorizeRoles(
	ctx context.Context,
	data roles.AuthorizeRolesData,
) error {
	// Validate
	if len(data.Roles) == 0 {
		return roles.ErrAuthorizeRoleInvalidRoles
	}

	if strings.TrimSpace(data.Service) == "" {
		return roles.ErrAuthorizeRoleInvalidService
	}

	if strings.TrimSpace(data.Namespace) == "" {
		return roles.ErrAuthorizeRoleInvalidNamespace
	}

	if strings.TrimSpace(data.Resource) == "" {
		return roles.ErrAuthorizeRoleInvalidResource
	}

	if strings.TrimSpace(data.Action) == "" {
		return roles.ErrAuthorizeRoleInvalidAction
	}

	// Get snapshot
	snapshot, err := s.projection.Snapshot()
	if err != nil {
		return fmt.Errorf("get snapshot: %w", err)
	}

	// Authorize roles
	for i := range data.Roles {
		rules, ok := snapshot[data.Roles[i]]
		if !ok {
			continue
		}

		for j := range rules {
			if rules[j].Match(data.Service + "/" + data.Namespace + "/" + data.Resource + "/" + data.Action) {
				return nil
			}
		}
	}

	return roles.ErrRoleInsufficientPermissions
}

// Rules

// CreateRule creates a new rule.
func (s *service) CreateRule(
	ctx context.Context,
	data roles.CreateRuleData,
) (*domain.Rule, error) {
	// Validation
	if strings.TrimSpace(data.RoleID) == "" {
		return nil, roles.ErrRuleInvalidRoleID
	}

	if strings.TrimSpace(data.Service) == "" {
		return nil, roles.ErrRuleInvalidService
	}

	if strings.TrimSpace(data.Namespace) == "" {
		return nil, roles.ErrRuleInvalidNamespace
	}

	if strings.TrimSpace(data.Resource) == "" {
		return nil, roles.ErrRuleInvalidResource
	}

	if strings.TrimSpace(data.Action) == "" {
		return nil, roles.ErrRuleInvalidAction
	}

	// Create rule
	rule, err := s.repository.CreateRule(
		ctx,
		repository.CreateRuleData(data),
	)
	if err != nil {
		return nil, fmt.Errorf("create rule: %w", err)
	}

	// Publish roles update
	s.pubRolesUpdate(ctx, sync.RuleCreated)

	return rule, nil
}

// SearchRules returns rules matching the search criteria.
func (s *service) SearchRules(
	ctx context.Context,
	data roles.SearchRulesData,
) (*roles.SearchRulesResult, error) {
	// Search rules
	items, err := s.repository.SearchRules(
		ctx,
		repository.SearchRulesData(data),
	)
	if err != nil {
		return nil, fmt.Errorf("search rules: %w", err)
	}

	return &roles.SearchRulesResult{
		Rules: items,
	}, nil
}

// UpdateRule updates a rule by ID.
func (s *service) UpdateRule(
	ctx context.Context,
	id uint64,
	data roles.UpdateRuleData,
) error {
	// Validate
	if data.RoleID != nil && strings.TrimSpace(*data.RoleID) == "" {
		return roles.ErrRuleInvalidRoleID
	}

	if data.Service != nil && strings.TrimSpace(*data.Service) == "" {
		return roles.ErrRuleInvalidService
	}

	if data.Namespace != nil && strings.TrimSpace(*data.Namespace) == "" {
		return roles.ErrRuleInvalidNamespace
	}

	if data.Resource != nil && strings.TrimSpace(*data.Resource) == "" {
		return roles.ErrRuleInvalidResource
	}

	if data.Action != nil && strings.TrimSpace(*data.Action) == "" {
		return roles.ErrRuleInvalidAction
	}

	// Update rule
	err := s.repository.UpdateRule(
		ctx,
		id,
		repository.UpdateRuleData(data),
	)
	if err != nil {
		return fmt.Errorf("update rule: %w", err)
	}

	// Publish roles update
	s.pubRolesUpdate(ctx, sync.RuleUpdated)

	return nil
}

// DeleteRule deletes a rule by ID.
func (s *service) DeleteRule(
	ctx context.Context,
	id uint64,
) error {
	// Delete rule
	if err := s.repository.DeleteRule(ctx, id); err != nil {
		return fmt.Errorf("delete rule: %w", err)
	}

	// Publish roles update
	s.pubRolesUpdate(ctx, sync.RuleDeleted)

	return nil
}

func (s *service) pubRolesUpdate(
	ctx context.Context,
	event sync.RolesUpdateEvent,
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
				Resource:  "Roles",
				Action:    "Sync",
			},
			Headers: messaging.Headers{},
			Body:    nil,
		},
	); err != nil {
		s.logger.ErrorContext(
			ctx,
			syncRolesUpdateMsg,
			slog.Any("error", err),
			slog.Any("event", event),
		)
	}

	if err := s.sync.PubRolesUpdate(ctx, event); err != nil {
		s.logger.ErrorContext(
			ctx,
			pubRolesUpdateMsg,
			slog.Any("error", err),
			slog.Any("event", event),
		)
	}
}
