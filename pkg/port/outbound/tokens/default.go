// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package tokens

import (
	"time"
)

const (
	// JWTTokenAudience is the JWT audience claim used for tokens in the auth service.
	JWTTokenAudience = "auth-service"

	// JWTLeeway is the duration used to account for clock skew during token validation.
	JWTLeeway = 5 * time.Second
)
