// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package domain

import (
	"time"
)

type (
	// Role stores role metadata and permissions.
	Role struct {
		ID          string
		Name        string
		Description string
		IsSystem    bool
		IsService   bool
		Rules       []Rule
		Updated     time.Time
		Created     time.Time
	}

	// Rule defines an allowed action for a specific role.
	Rule struct {
		ID        uint64
		RoleID    string
		Service   string
		Namespace string
		Resource  string
		Action    string
		Updated   time.Time
		Created   time.Time
	}
)

// Method returns the resource method identifier for the rule.
func (r *Rule) Method() string {
	return r.Service + "/" + r.Namespace + "/" + r.Resource + "/" + r.Action
}
