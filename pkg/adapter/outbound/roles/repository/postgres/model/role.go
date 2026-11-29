// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package model

import (
	"time"
)

type (
	// Role represents a role stored in the database.
	Role struct {
		ID          string    `gorm:"column:id"`
		Name        string    `gorm:"column:name"`
		Description string    `gorm:"column:description"`
		IsSystem    bool      `gorm:"column:is_system"`
		IsService   bool      `gorm:"column:is_service"`
		Rules       []Rule    `gorm:"foreignKey:RoleID;references:ID"`
		Updated     time.Time `gorm:"column:updated"`
		Created     time.Time `gorm:"column:created"`
	}
)

// TableName returns the database table name for the role model.
func (Role) TableName() string {
	return "auth_roles"
}
