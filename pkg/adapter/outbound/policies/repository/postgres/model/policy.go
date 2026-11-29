// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package model

import (
	"time"

	"github.com/google/uuid"
	"go.microcore.dev/auth-service/pkg/domain"
)

type (
	// Policy represents a policy stored in the database.
	Policy struct {
		ID         uuid.UUID               `gorm:"column:id"`
		Service    string                  `gorm:"column:service"`
		Namespace  string                  `gorm:"column:namespace"`
		Resource   string                  `gorm:"column:resource"`
		Action     string                  `gorm:"column:action"`
		Access     domain.PolicyAccess     `gorm:"column:access"`
		RequireMFA domain.PolicyRequireMFA `gorm:"column:require_mfa"`
		TokenType  domain.PolicyTokenType  `gorm:"column:token_type"`
		Updated    time.Time               `gorm:"column:updated"`
		Created    time.Time               `gorm:"column:created"`
	}
)

// TableName returns the database table name for Policy.
func (Policy) TableName() string {
	return "auth_policies"
}
