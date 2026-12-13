// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package lru

import (
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	lru "github.com/hashicorp/golang-lru"
	"go.microcore.dev/auth-service/pkg/port/outbound/tokens/cache/local"
)

type (
	// AdapterConfig provides service tokens local cache adapter configuration.
	AdapterConfig struct {
		Config *Config
		Logger *slog.Logger
	}

	adapter struct {
		cache *lru.Cache
		mu    sync.Mutex
	}

	// item stores a cached token and its expiration time.
	item struct {
		result  any
		expires time.Time
	}
)

// NewAdapter creates a new instance of the adapter.
func NewAdapter(config *AdapterConfig) (local.Local, error) {
	// Validate
	if config == nil {
		return nil, errors.New("config is nil")
	}

	if config.Config == nil {
		return nil, errors.New("cache config is nil")
	}

	if config.Config.Size == 0 {
		return nil, errors.New("cache size not defined")
	}

	c, err := lru.New(config.Config.Size)
	if err != nil {
		return nil, fmt.Errorf("new cache: %w", err)
	}

	return &adapter{
		cache: c,
		mu:    sync.Mutex{},
	}, nil
}

// Get retrieves a cached token by key if it exists and is not expired.
func (a *adapter) Get(key string) (any, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if val, ok := a.cache.Get(key); ok {
		item, ok := val.(item)
		if !ok {
			a.cache.Remove(key)
			return nil, false
		}

		if time.Now().Before(item.expires) {
			return item.result, true
		}

		// expired, remove
		a.cache.Remove(key)
	}

	return nil, false
}

// Set stores a token in the cache with a TTL.
func (a *adapter) Set(
	key string,
	result any,
	ttl time.Duration,
) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.cache.Add(
		key,
		item{
			result:  result,
			expires: time.Now().Add(ttl),
		},
	)
}
