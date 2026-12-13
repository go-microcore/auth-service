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
	"go.microcore.dev/auth-service/pkg/adapter/outbound/tokens/repository/postgres/model"
	"go.microcore.dev/auth-service/pkg/domain"
	"go.microcore.dev/auth-service/pkg/port/outbound/tokens/repository"
	"go.microcore.dev/runtime/db/postgres"
)

type (
	// AdapterConfig provides service tokens repository adapter configuration.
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

// CreateServiceToken creates a new service token.
func (a *adapter) CreateServiceToken(
	ctx context.Context,
	data repository.CreateServiceTokenData,
) (*domain.ServiceToken, error) {
	// Create model
	obj := model.ServiceToken{
		ID:          data.ID,
		Name:        data.Name,
		Roles:       data.Roles,
		Description: data.Description,
		Created:     time.Now().UTC(),
	}

	// Save role to database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Create(&obj)

	if transaction.Error != nil {
		if err := mapError(transaction.Error); err != nil {
			return nil, err
		}

		return nil, fmt.Errorf("create: %w", transaction.Error)
	}

	return mapServiceToken(obj), nil
}

// SearchServiceTokens retrieves service tokens from the database based on filter criteria.
func (a *adapter) SearchServiceTokens(
	ctx context.Context,
	data repository.SearchServiceTokensData,
) ([]domain.ServiceToken, error) {
	// Create query with context
	query := a.postgresManager.Client().WithContext(ctx)

	// Search by id
	if len(data.ID) > 0 {
		query = query.Where("id IN ?", data.ID)
	}

	// Search by name
	if len(data.Name) > 0 {
		query = query.Where("name IN ?", data.Name)
	}

	items := []model.ServiceToken{}

	// Get items from database
	if err := query.
		Order("created DESC").
		Find(&items).
		Error; err != nil {
		return nil, fmt.Errorf("find: %w", err)
	}

	// Make res
	res := make([]domain.ServiceToken, len(items))
	for i := range items {
		res[i] = *mapServiceToken(items[i])
	}

	return res, nil
}

// DeleteServiceToken deletes an service token by ID.
func (a *adapter) DeleteServiceToken(
	ctx context.Context,
	id uuid.UUID,
) error {
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Delete(&model.ServiceToken{}, "id = ?", id.String())

	if transaction.Error != nil {
		return fmt.Errorf("delete: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrServiceTokenNotFound
	}

	return nil
}

// ExistServiceToken checks whether a service token exists.
func (a *adapter) ExistServiceToken(
	ctx context.Context,
	id uuid.UUID,
) (bool, error) {
	var count int64

	if err := a.postgresManager.Client().
		WithContext(ctx).
		Model(&model.ServiceToken{}).
		Where("id = ?", id.String()).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("exist: %w", err)
	}

	return count > 0, nil
}

// Helpers

func mapServiceToken(mod model.ServiceToken) *domain.ServiceToken {
	return &domain.ServiceToken{
		ID:          mod.ID,
		Name:        mod.Name,
		Roles:       []string(mod.Roles),
		Description: mod.Description,
		Created:     mod.Created,
	}
}

func mapError(err error) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.ConstraintName {
		case "uq_auth_service_tokens_name":
			return repository.ErrServiceTokenExist
		case "auth_service_tokens_name_not_empty":
			return repository.ErrInvalidName
		case "auth_service_tokens_roles_not_empty":
			return repository.ErrInvalidRoles
		case "auth_service_tokens_description_not_empty":
			return repository.ErrInvalidDescription
		default:
			return err
		}
	}

	return nil
}
