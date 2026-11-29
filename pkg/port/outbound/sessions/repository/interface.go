// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"context"
	"time"

	"go.microcore.dev/auth-service/pkg/domain"
)

type (
	// Repository defines persistence operations for runtime user sessions
	// and their associated devices.
	Repository interface {
		NewSession(
			ctx context.Context,
			accountID uint64,
			session *domain.Session,
			expire time.Duration,
		) error

		RefreshSession(
			ctx context.Context,
			accountID uint64,
			device string,
			jti string,
			expire time.Duration,
		) error

		DeleteSession(
			ctx context.Context,
			accountID uint64,
			device string,
		) error

		GetSession(
			ctx context.Context,
			accountID uint64,
			device string,
		) (*domain.Session, error)

		GetSessions(
			ctx context.Context,
			accountID uint64,
		) ([]domain.Session, error)

		UpsertSession(
			ctx context.Context,
			data UpsertSessionData,
		) (bool, error)
	}
)
