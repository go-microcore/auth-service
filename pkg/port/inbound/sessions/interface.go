// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package sessions

import (
	"context"
)

type (
	// Sessions defines the sessions usecase contract.
	Sessions interface {
		TerminateDeviceSession(
			ctx context.Context,
			data TerminateDeviceSessionData,
		) error

		TerminateAccountSessions(
			ctx context.Context,
			accountID uint64,
		) error

		ListAccountSessions(
			ctx context.Context,
			accountID uint64,
		) (*ListSessionsResult, error)
	}
)
