// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"time"

	"go.microcore.dev/auth-service/pkg/domain"
)

type (
	// UpsertSessionData stores session data for insert or update operations.
	UpsertSessionData struct {
		JTI       string
		AccountID uint64
		Device    string
		Expire    time.Duration
		Metadata  domain.SessionMetadata
	}
)
