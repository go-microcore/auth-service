// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package reconciler

import (
	"context"
)

type (
	// TaskHandler defines the task callback.
	TaskHandler func(ctx context.Context) error
)
