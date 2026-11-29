// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package redis

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.microcore.dev/auth-service/pkg/port/outbound/roles/sync"
	"go.microcore.dev/runtime/db/redis"
)

type (
	// AdapterConfig provides roles sync adapter configuration.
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

// SubRolesUpdate subscribes to the "roles:update" Redis channel and listens for role
// update events. When a message is received, it triggers an update of the in-memory roles
// cache. The subscription runs until the provided context is canceled. This ensures that
// all service replicas keep their in-memory cache in sync with role changes.
//
//nolint:gocognit,cyclop,funlen // need refactoring
func (a *adapter) SubRolesUpdate(
	ctx context.Context,
	handler sync.RolesUpdateHandler,
) {
	go func() {
		// Set initial backoff
		backoff := a.config.Backoff.Initial

		for {
			// Shutdown handle
			if ctx.Err() != nil {
				return
			}

			pubsub := a.redisManager.Client().Subscribe(ctx, "roles:update")

			a.logger.DebugContext(
				ctx,
				"subscribed to redis channel",
				slog.String("channel", "roles:update"),
			)

			for {
				msg, err := pubsub.ReceiveMessage(ctx)
				if err != nil {
					// Shutdown handle
					if ctx.Err() != nil {
						a.logger.DebugContext(
							ctx,
							"redis subscription stopped by context",
							slog.String("channel", "roles:update"),
						)

						// Close connection
						if err = pubsub.Close(); err != nil {
							a.logger.ErrorContext(
								ctx,
								"close redis channel",
								slog.String("channel", "roles:update"),
								slog.Any("error", err),
							)
						}

						return
					}

					// Disconnect
					a.logger.InfoContext(
						ctx,
						"redis subscription reconnecting...",
						slog.String("channel", "roles:update"),
						slog.Any("error", err),
						slog.String("backoff", backoff.String()),
					)

					// Close connection
					if err = pubsub.Close(); err != nil {
						a.logger.ErrorContext(
							ctx,
							"close redis channel",
							slog.String("channel", "roles:update"),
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
					"received roles update event",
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

// PubRolesUpdate publishes a role update event to the Redis channel.
func (a *adapter) PubRolesUpdate(
	ctx context.Context,
	event sync.RolesUpdateEvent,
) error {
	if err := a.redisManager.Client().
		Publish(
			ctx,
			"roles:update",
			string(event),
		).
		Err(); err != nil {
		return fmt.Errorf("publish: %w", err)
	}

	return nil
}
