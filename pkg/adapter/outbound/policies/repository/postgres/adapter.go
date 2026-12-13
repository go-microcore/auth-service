// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package postgres

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"go.microcore.dev/auth-service/pkg/adapter/outbound/policies/repository/postgres/model"
	"go.microcore.dev/auth-service/pkg/domain"
	"go.microcore.dev/auth-service/pkg/port/outbound/policies/repository"
	"go.microcore.dev/runtime/db/postgres"
	"gorm.io/gorm"
)

type (
	// AdapterConfig provides templates repository adapter configuration.
	AdapterConfig struct {
		Logger          *slog.Logger
		PostgresManager postgres.Manager
	}

	adapter struct {
		logger          *slog.Logger
		postgresManager postgres.Manager
	}
)

// NewAdapter creates a new instance of the adapter.
func NewAdapter(config *AdapterConfig) repository.Repository {
	return &adapter{
		logger:          config.Logger,
		postgresManager: config.PostgresManager,
	}
}

func (a *adapter) CreatePolicy(
	ctx context.Context,
	data repository.CreatePolicyData,
) (*domain.Policy, error) {
	now := time.Now().UTC()

	// Create model
	obj := model.Policy{
		ID:         uuid.New(),
		Service:    data.Service,
		Namespace:  data.Namespace,
		Resource:   data.Resource,
		Action:     data.Action,
		Access:     data.Access,
		RequireMFA: data.RequireMFA,
		TokenType:  data.TokenType,
		Updated:    now,
		Created:    now,
	}

	// Save model to database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Create(&obj)

	if transaction.Error != nil {
		if err := mapError(transaction.Error); err != nil {
			return nil, err
		}

		return nil, fmt.Errorf("create: %w", transaction.Error)
	}

	return mapObj(&obj), nil
}

func (a *adapter) SearchPolicies(
	ctx context.Context,
	data repository.SearchPoliciesData,
) (*repository.SearchPoliciesResult, error) {
	// Normalize pagination
	data.Pagination.Normalize()

	// Create query with context
	query := a.postgresManager.Client().
		WithContext(ctx).
		Model(&model.Policy{})

	// Search by id
	if len(data.Filter.ID) > 0 {
		query = query.Where("id IN ?", data.Filter.ID)
	}

	// Search by service
	if len(data.Filter.Service) > 0 {
		query = query.Where("service IN ?", data.Filter.Service)
	}

	// Search by namespace
	if len(data.Filter.Namespace) > 0 {
		query = query.Where("namespace IN ?", data.Filter.Namespace)
	}

	// Search by resource
	if len(data.Filter.Resource) > 0 {
		query = query.Where("resource IN ?", data.Filter.Resource)
	}

	// Search by action
	if len(data.Filter.Action) > 0 {
		query = query.Where("action IN ?", data.Filter.Action)
	}

	// Search by access
	if len(data.Filter.Access) > 0 {
		query = query.Where("access IN ?", data.Filter.Access)
	}

	// Search by require_mfa
	if len(data.Filter.RequireMFA) > 0 {
		query = query.Where("require_mfa = ?", data.Filter.RequireMFA)
	}

	// Search by token_type
	if len(data.Filter.TokenType) > 0 {
		query = query.Where("token_type IN ?", data.Filter.TokenType)
	}

	// Count matching records
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("count: %w", err)
	}

	// Define allowed sorting fields
	sortFields := map[string]string{
		"service":     "service",
		"namespace":   "namespace",
		"resource":    "resource",
		"action":      "action",
		"access":      "access",
		"require_mfa": "require_mfa",
		"token_type":  "token_type",
		"created":     "created",
	}

	sortBy, ok := sortFields[data.Pagination.SortBy]
	if !ok {
		sortBy = "created"
	}

	// Determine sorting direction
	direction := "ASC"
	if data.Pagination.Descending {
		direction = "DESC"
	}

	// Calculate offset.
	offset := (data.Pagination.Page - 1) * data.Pagination.Limit

	items := []model.Policy{}

	// Get items from database
	if err := query.
		Order(sortBy + " " + direction).
		Order("id ASC").
		Offset(int(offset)).
		Limit(int(data.Pagination.Limit)).
		Find(&items).Error; err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}

	// Make res
	res := make([]domain.Policy, len(items))
	for i := range items {
		res[i] = *mapObj(&items[i])
	}

	return &repository.SearchPoliciesResult{
		Items:      res,
		Page:       data.Pagination.Page,
		Limit:      data.Pagination.Limit,
		SortBy:     sortBy,
		Descending: data.Pagination.Descending,
		Total:      uint64(total),
	}, nil
}

func (a *adapter) GetPolicy(
	ctx context.Context,
	id uuid.UUID,
) (*domain.Policy, error) {
	// Create query with context
	query := a.postgresManager.Client().
		WithContext(ctx).
		Where("id = ?", id)

	var item model.Policy

	// Get item from database
	if err := query.
		First(&item).
		Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, repository.ErrPolicyNotFound
		}

		return nil, fmt.Errorf("find: %w", err)
	}

	return mapObj(&item), nil
}

func (a *adapter) UpdatePolicy(
	ctx context.Context,
	id uuid.UUID,
	data repository.UpdatePolicyData,
) error {
	fields := make(map[string]any)

	// Update field service
	if data.Service != nil {
		fields["service"] = *data.Service
	}

	// Update field namespace
	if data.Namespace != nil {
		fields["namespace"] = *data.Namespace
	}

	// Update field resource
	if data.Resource != nil {
		fields["resource"] = *data.Resource
	}

	// Update field action
	if data.Action != nil {
		fields["action"] = *data.Action
	}

	// Update field access
	if data.Access != nil {
		fields["access"] = *data.Access
	}

	// Update field require_mfa
	if data.RequireMFA != nil {
		fields["require_mfa"] = *data.RequireMFA
	}

	// Update field token_type
	if data.TokenType != nil {
		fields["token_type"] = *data.TokenType
	}

	if len(fields) == 0 {
		return nil
	}

	// Set updated field
	fields["updated"] = time.Now().UTC()

	// Update item in database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Model(&model.Policy{}).
		Where("id = ?", id).
		Updates(fields)

	if transaction.Error != nil {
		if err := mapError(transaction.Error); err != nil {
			return err
		}

		return fmt.Errorf("update: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrPolicyNotFound
	}

	return nil
}

func (a *adapter) DeletePolicy(
	ctx context.Context,
	id uuid.UUID,
) error {
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Delete(&model.Policy{}, "id = ?", id)

	if transaction.Error != nil {
		return fmt.Errorf("delete: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrPolicyNotFound
	}

	return nil
}

// Helpers

func mapObj(mod *model.Policy) *domain.Policy {
	if mod == nil {
		return nil
	}

	return &domain.Policy{
		ID:         mod.ID,
		Service:    mod.Service,
		Namespace:  mod.Namespace,
		Resource:   mod.Resource,
		Action:     mod.Action,
		Access:     mod.Access,
		RequireMFA: mod.RequireMFA,
		TokenType:  mod.TokenType,
		Updated:    mod.Updated,
		Created:    mod.Created,
	}
}

func mapError(err error) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.ConstraintName {
		case "uq_auth_policies_unique_policy":
			return repository.ErrPolicyAlreadyExists
		case "auth_policies_service_not_empty":
			return repository.ErrInvalidService
		case "auth_policies_namespace_not_empty":
			return repository.ErrInvalidNamespace
		case "auth_policies_resource_not_empty":
			return repository.ErrInvalidResource
		case "auth_policies_action_not_empty":
			return repository.ErrInvalidAction
		case "auth_policies_access_valid":
			return repository.ErrInvalidAccess
		case "auth_policies_require_mfa_valid":
			return repository.ErrInvalidRequireMFA
		case "auth_policies_token_type_valid":
			return repository.ErrInvalidTokenType
		case "auth_policies_policy_fields_valid":
			return repository.ErrInvalidPolicyFields
		default:
			return err
		}
	}

	return nil
}
