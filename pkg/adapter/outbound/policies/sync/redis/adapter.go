// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package redis

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.microcore.dev/auth-service/pkg/port/outbound/policies/sync"
	"go.microcore.dev/runtime/db/redis"
)

type (
	// AdapterConfig provides policies sync adapter configuration.
	AdapterConfig struct {
		Config       *Config
		Logger       *slog.Logger
		RedisManager redis.Manager
	}

	adapter struct {
		config       *Config
		logger       *slog.Logger
		redisManager redis.Manager
	}
)

// NewAdapter creates a new instance of the adapter.
func NewAdapter(config *AdapterConfig) sync.Sync {
	return &adapter{
		config:       config.Config,
		logger:       config.Logger,
		redisManager: config.RedisManager,
	}
}

// SubPoliciesUpdate subscribes to the "policies:update" Redis channel and listens for policies
// update events. When a message is received, it triggers an update of the in-memory policies
// cache. The subscription runs until the provided context is canceled. This ensures that
// all service replicas keep their in-memory cache in sync with policies changes.
//
//nolint:gocognit,cyclop,funlen // need refactoring
func (a *adapter) SubPoliciesUpdate(
	ctx context.Context,
	handler sync.PoliciesUpdateHandler,
) {
	go func() {
		// Set initial backoff
		backoff := a.config.Backoff.Initial

		for {
			// Shutdown handle
			if ctx.Err() != nil {
				return
			}

			pubsub := a.redisManager.Client().Subscribe(ctx, "policies:update")

			a.logger.DebugContext(
				ctx,
				"subscribed to redis channel",
				slog.String("channel", "policies:update"),
			)

			for {
				msg, err := pubsub.ReceiveMessage(ctx)
				if err != nil {
					// Shutdown handle
					if ctx.Err() != nil {
						a.logger.DebugContext(
							ctx,
							"redis subscription stopped by context",
							slog.String("channel", "policies:update"),
						)

						// Close connection
						if err = pubsub.Close(); err != nil {
							a.logger.ErrorContext(
								ctx,
								"close redis channel",
								slog.String("channel", "policies:update"),
								slog.Any("error", err),
							)
						}

						return
					}

					// Disconnect
					a.logger.InfoContext(
						ctx,
						"redis subscription reconnecting...",
						slog.String("channel", "policies:update"),
						slog.Any("error", err),
						slog.String("backoff", backoff.String()),
					)

					// Close connection
					if err = pubsub.Close(); err != nil {
						a.logger.ErrorContext(
							ctx,
							"close redis channel",
							slog.String("channel", "policies:update"),
							slog.Any("error", err),
						)
					}

					break // Reconnect
				}

				// Set initial backoff
				backoff = a.config.Backoff.Initial

				// Message recevied
				a.logger.DebugContext(
					ctx,
					"received policies update event",
					slog.String("payload", msg.Payload),
				)

				// Emit event
				if err := handler(ctx); err != nil {
					a.logger.ErrorContext(
						ctx,
						"emit event",
						slog.Any("error", err),
					)
				}
			}

			select {
			case <-time.After(backoff):
			case <-ctx.Done():
				return
			}

			if backoff < a.config.Backoff.Max {
				backoff = time.Duration(
					int64(backoff) * a.config.Backoff.Multiplier,
				)
			}
		}
	}()
}

// PubPoliciesUpdate publishes a policies update event to the Redis channel.
func (a *adapter) PubPoliciesUpdate(
	ctx context.Context,
	event sync.PoliciesUpdateEvent,
) error {
	if err := a.redisManager.Client().
		Publish(
			ctx,
			"policies:update",
			string(event),
		).
		Err(); err != nil {
		return fmt.Errorf("publish: %w", err)
	}

	return nil
}
