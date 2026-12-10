// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package model

import (
	"time"
)

type (
	// Rule represents a rule stored in the database.
	Rule struct {
		ID        uint64    `gorm:"column:id"`
		RoleID    string    `gorm:"column:role_id"`
		Service   string    `gorm:"column:service"`
		Namespace string    `gorm:"column:namespace"`
		Resource  string    `gorm:"column:resource"`
		Action    string    `gorm:"column:action"`
		Updated   time.Time `gorm:"column:updated"`
		Created   time.Time `gorm:"column:created"`
	}
)

// TableName returns the database table name for the rule model.
func (Rule) TableName() string {
	return "auth_rules"
}
