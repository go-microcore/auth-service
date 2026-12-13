// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package sessions

import (
	"go.microcore.dev/auth-service/pkg/domain"
)

type (
	// Data

	// TerminateDeviceSessionData represents the data required to log out a specific device for a user.
	TerminateDeviceSessionData struct {
		AccountID uint64
		Device    string
	}

	// Result

	// ListSessionsResult represents the details of a device session.
	ListSessionsResult struct {
		Sessions []domain.Session
	}
)
