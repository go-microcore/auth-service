// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package reconciler

import (
	"context"
	"log/slog"
	"time"

	"go.microcore.dev/auth-service/pkg/port/outbound/policies/reconciler"
)

type (
	// AdapterConfig provides policies reconciler adapter configuration.
	AdapterConfig struct {
		Config *Config
		Logger *slog.Logger
	}

	adapter struct {
		config *Config
		logger *slog.Logger
	}
)

// NewAdapter creates a new instance of the adapter.
func NewAdapter(config *AdapterConfig) reconciler.Reconciler {
	return &adapter{
		config: config.Config,
		logger: config.Logger,
	}
}

// Run periodically triggers a projection rebuild to ensure the in-memory policies
// snapshot stays consistent with the source of truth. It serves as a fallback
// mechanism in case PUB/SUB update events are missed or not delivered, guaranteeing
// eventual consistency. The loop runs until the provided context is canceled.
func (a *adapter) Run(
	ctx context.Context,
	handler reconciler.TaskHandler,
) {
	go func() {
		run := func() {
			if err := handler(ctx); err != nil {
				a.logger.ErrorContext(
					ctx,
					"scheduled task execution failed",
					slog.Any("error", err),
				)
			}
		}

		run()

		ticker := time.NewTicker(a.config.Interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				a.logger.DebugContext(
					ctx,
					"tick",
				)
				run()

			case <-ctx.Done():
				a.logger.DebugContext(
					ctx,
					"stopped",
				)

				return
			}
		}
	}()
}
