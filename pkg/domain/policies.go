// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package domain

import (
	"time"

	"github.com/google/uuid"
)

type (
	// Policy stores an authorization policy for a service method.
	Policy struct {
		ID         uuid.UUID
		Service    string
		Namespace  string
		Resource   string
		Action     string
		Access     PolicyAccess
		RequireMFA PolicyRequireMFA
		TokenType  PolicyTokenType
		Updated    time.Time
		Created    time.Time
	}

	// PolicyAccess is the policy access level.
	PolicyAccess string

	// PolicyRequireMFA indicates whether MFA is required by a policy.
	PolicyRequireMFA string

	// PolicyTokenType is the token type allowed by a policy.
	PolicyTokenType string
)

const (
	// PolicyAccessPublic allows unauthenticated access.
	PolicyAccessPublic PolicyAccess = "POLICY_ACCESS_PUBLIC"

	// PolicyAccessProtected requires authentication.
	PolicyAccessProtected PolicyAccess = "POLICY_ACCESS_PROTECTED"

	// PolicyRequireMFAUnspecified indicates that MFA is required.
	PolicyRequireMFAUnspecified PolicyRequireMFA = "POLICY_REQUIRE_MFA_UNSPECIFIED"

	// PolicyRequireMFAYes indicates that MFA is required.
	PolicyRequireMFAYes PolicyRequireMFA = "POLICY_REQUIRE_MFA_YES"

	// PolicyRequireMFANo indicates that MFA is not required.
	PolicyRequireMFANo PolicyRequireMFA = "POLICY_REQUIRE_MFA_NO"

	// PolicyTokenTypeUnspecified allows account tokens.
	PolicyTokenTypeUnspecified PolicyTokenType = "POLICY_TOKEN_TYPE_UNSPECIFIED"

	// PolicyTokenTypeAccount allows account tokens.
	PolicyTokenTypeAccount PolicyTokenType = "POLICY_TOKEN_TYPE_ACCOUNT"

	// PolicyTokenTypeService allows service tokens.
	PolicyTokenTypeService PolicyTokenType = "POLICY_TOKEN_TYPE_SERVICE"

	// PolicyTokenTypeAny allows any supported token type.
	PolicyTokenTypeAny PolicyTokenType = "POLICY_TOKEN_TYPE_ANY"
)
