// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

// Package model defines database models for service tokens repository adapter.
package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type (
	// ServiceToken represents a service access token stored in the database.
	ServiceToken struct {
		ID          uuid.UUID      `gorm:"column:id"`
		Name        string         `gorm:"column:name"`
		Roles       pq.StringArray `gorm:"column:roles;type:text[]"`
		Description string         `gorm:"column:description"`
		Created     time.Time      `gorm:"column:created"`
	}
)

// TableName returns the database table name for the service token model.
func (ServiceToken) TableName() string {
	return "auth_service_tokens"
}
