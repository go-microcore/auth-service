// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"github.com/google/uuid"
	"go.microcore.dev/auth-service/pkg/domain"
)

type (
	// Data

	// CreatePolicyData holds the input data for creating a new policy.
	CreatePolicyData struct {
		Service    string
		Namespace  string
		Resource   string
		Action     string
		Access     domain.PolicyAccess
		RequireMFA domain.PolicyRequireMFA
		TokenType  domain.PolicyTokenType
	}

	// SearchPoliciesData defines the filters and pagination options used to search for policies.
	SearchPoliciesData struct {
		Filter     SearchPoliciesFilterData
		Pagination SearchPoliciesPaginationData
	}

	// SearchPoliciesFilterData defines the filters used to narrow down policies search results.
	SearchPoliciesFilterData struct {
		ID         []uuid.UUID
		Service    []string
		Namespace  []string
		Resource   []string
		Action     []string
		Access     []domain.PolicyAccess
		RequireMFA []domain.PolicyRequireMFA
		TokenType  []domain.PolicyTokenType
	}

	// SearchPoliciesPaginationData defines the pagination and sorting options for policies search results.
	SearchPoliciesPaginationData struct {
		Page       uint32
		Limit      uint32
		SortBy     string
		Descending bool
	}

	// UpdatePolicyData represents partial policy update.
	UpdatePolicyData struct {
		Service    *string
		Namespace  *string
		Resource   *string
		Action     *string
		Access     *domain.PolicyAccess
		RequireMFA *domain.PolicyRequireMFA
		TokenType  *domain.PolicyTokenType
	}

	// Results

	// SearchPoliciesResult contains the policies returned by a search.
	SearchPoliciesResult struct {
		Items      []domain.Policy
		Page       uint32
		Limit      uint32
		SortBy     string
		Descending bool
		Total      uint64
	}
)

const (
	paginationPage   = 1
	paginationLimit  = 20
	paginationSortBy = 100
)

// Normalize applies default values and enforces pagination limits.
func (p *SearchPoliciesPaginationData) Normalize() {
	if p.Page < paginationPage {
		p.Page = paginationPage
	}

	if p.Limit < paginationLimit {
		p.Limit = paginationLimit
	}

	if p.Limit > paginationSortBy {
		p.Limit = paginationSortBy
	}

	if p.SortBy == "" {
		p.SortBy = "created"
	}
}
