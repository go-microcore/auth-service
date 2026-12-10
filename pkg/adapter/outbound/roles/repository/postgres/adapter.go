// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package postgres

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.microcore.dev/auth-service/pkg/adapter/outbound/roles/repository/postgres/model"
	"go.microcore.dev/auth-service/pkg/domain"
	"go.microcore.dev/auth-service/pkg/port/outbound/roles/repository"
	"go.microcore.dev/runtime/db/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type (
	// AdapterConfig provides roles repository adapter configuration.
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

// Roles

// CreateRole creates a new role in the database.
func (a *adapter) CreateRole(
	ctx context.Context,
	data repository.CreateRoleData,
) (*domain.Role, error) {
	now := time.Now().UTC()

	// Create model
	obj := model.Role{
		ID:          data.ID,
		Name:        data.Name,
		Description: data.Description,
		IsSystem:    data.IsSystem,
		IsService:   data.IsService,
		Rules:       []model.Rule{},
		Updated:     now,
		Created:     now,
	}

	// Save role to database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Clauses(
			clause.OnConflict{
				Columns:   []clause.Column{{Name: "id"}},
				DoNothing: true,
			},
		).
		Create(&obj)

	if transaction.Error != nil {
		return nil, fmt.Errorf("create: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return nil, repository.ErrRoleExistID
	}

	return mapRole(obj), nil
}

// SearchRoles retrieves roles from the database according to filter criteria.
func (a *adapter) SearchRoles(
	ctx context.Context,
	data repository.SearchRolesData,
) ([]domain.Role, error) {
	// Create query with context
	query := a.postgresManager.Client().WithContext(ctx)

	if len(data.ID) > 0 {
		query = query.Where("id IN ?", data.ID)
	}

	if len(data.Name) > 0 {
		query = query.Where("name IN ?", data.Name)
	}

	if data.IsSystem != nil {
		query = query.Where("is_system = ?", *data.IsSystem)
	}

	if data.IsService != nil {
		query = query.Where("is_service = ?", *data.IsService)
	}

	items := []model.Role{}

	// Get items from database
	if err := query.
		Preload("Rules", func(db *gorm.DB) *gorm.DB {
			return db.Order("created DESC")
		}).
		Order("created DESC").
		Find(&items).Error; err != nil {
		return nil, fmt.Errorf("find: %w", err)
	}

	// Make res
	res := make([]domain.Role, len(items))
	for i := range items {
		res[i] = *mapRole(items[i])
	}

	return res, nil
}

// UpdateRole updates role fields.
func (a *adapter) UpdateRole(
	ctx context.Context,
	id string,
	data repository.UpdateRoleData,
) error {
	fields := make(map[string]any)

	// Update field id
	if data.ID != nil {
		fields["id"] = *data.ID
	}

	// Update field name
	if data.Name != nil {
		fields["name"] = *data.Name
	}

	// Update field description
	if data.Description != nil {
		fields["description"] = *data.Description
	}

	// Update field is_system
	if data.IsSystem != nil {
		fields["is_system"] = *data.IsSystem
	}

	// Update field is_service
	if data.IsService != nil {
		fields["is_service"] = *data.IsService
	}

	if len(fields) == 0 {
		return nil
	}

	// Set updated field
	fields["updated"] = time.Now().UTC()

	// Update item in database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Model(&model.Role{}).
		Where("id = ?", id).
		Updates(fields)

	if transaction.Error != nil {
		return fmt.Errorf("update: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrRoleNotFound
	}

	return nil
}

// DeleteRole deletes a role by ID.
func (a *adapter) DeleteRole(
	ctx context.Context,
	id string,
) error {
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Delete(&model.Role{}, "id = ?", id)

	if transaction.Error != nil {
		return fmt.Errorf("delete: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrRoleNotFound
	}

	return nil
}

// Rules

// CreateRule creates a new rule in the database.
func (a *adapter) CreateRule(
	ctx context.Context,
	data repository.CreateRuleData,
) (*domain.Rule, error) {
	now := time.Now().UTC()

	// Create model
	obj := model.Rule{
		RoleID:    data.RoleID,
		Service:   data.Service,
		Namespace: data.Namespace,
		Resource:  data.Resource,
		Action:    data.Action,
		Updated:   now,
		Created:   now,
	}

	// Save role to database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Clauses(
			clause.OnConflict{
				OnConstraint: "uq_auth_rules_unique_rule",
				DoNothing:    true,
			},
		).
		Create(&obj)

	if transaction.Error != nil {
		return nil, fmt.Errorf("create: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return nil, repository.ErrRuleExist
	}

	return mapRule(obj), nil
}

// SearchRules retrieves rules from the database according to filter criteria.
func (a *adapter) SearchRules(
	ctx context.Context,
	data repository.SearchRulesData,
) ([]domain.Rule, error) {
	// Create query with context
	query := a.postgresManager.Client().WithContext(ctx)

	if len(data.ID) > 0 {
		query = query.Where("id IN ?", data.ID)
	}

	if len(data.RoleID) > 0 {
		query = query.Where("role_id IN ?", data.RoleID)
	}

	if data.Service != nil {
		query = query.Where("service IN ?", data.Service)
	}

	if data.Namespace != nil {
		query = query.Where("namespace IN ?", data.Namespace)
	}

	if data.Resource != nil {
		query = query.Where("resource IN ?", data.Resource)
	}

	if data.Action != nil {
		query = query.Where("action IN ?", data.Action)
	}

	items := []model.Rule{}

	// Get items from database
	if err := query.
		Order("created DESC").
		Find(&items).Error; err != nil {
		return nil, fmt.Errorf("find: %w", err)
	}

	// Make res
	res := make([]domain.Rule, len(items))
	for i := range items {
		res[i] = *mapRule(items[i])
	}

	return res, nil
}

// UpdateRule updates rule fields by ID.
func (a *adapter) UpdateRule(
	ctx context.Context,
	id uint64,
	data repository.UpdateRuleData,
) error {
	fields := make(map[string]any)

	// Update field role_id
	if data.RoleID != nil {
		fields["role_id"] = *data.RoleID
	}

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

	if len(fields) == 0 {
		return nil
	}

	// Set updated field
	fields["updated"] = time.Now().UTC()

	// Update item in database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Model(&model.Rule{}).
		Where("id = ?", id).
		Updates(fields)

	if transaction.Error != nil {
		return fmt.Errorf("update: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrRuleNotFound
	}

	return nil
}

// DeleteRule deletes a rule by ID.
func (a *adapter) DeleteRule(
	ctx context.Context,
	id uint64,
) error {
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Delete(&model.Rule{}, "id = ?", id)

	if transaction.Error != nil {
		return fmt.Errorf("delete: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrRuleNotFound
	}

	return nil
}

// Helpers

func mapRole(mod model.Role) *domain.Role {
	rules := make([]domain.Rule, len(mod.Rules))
	for i := range mod.Rules {
		rules[i] = *mapRule(mod.Rules[i])
	}

	return &domain.Role{
		ID:          mod.ID,
		Name:        mod.Name,
		Description: mod.Description,
		IsSystem:    mod.IsSystem,
		IsService:   mod.IsService,
		Rules:       rules,
		Updated:     mod.Updated,
		Created:     mod.Created,
	}
}

func mapRule(mod model.Rule) *domain.Rule {
	return &domain.Rule{
		ID:        mod.ID,
		RoleID:    mod.RoleID,
		Service:   mod.Service,
		Namespace: mod.Namespace,
		Resource:  mod.Resource,
		Action:    mod.Action,
		Updated:   mod.Updated,
		Created:   mod.Created,
	}
}
