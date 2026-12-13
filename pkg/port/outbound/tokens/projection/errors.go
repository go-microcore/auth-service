// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package projection

import (
	"go.microcore.dev/runtime/errors"
)

// ErrSnapshotNotReady indicates that the projection snapshot
// has not been initialized yet.
var ErrSnapshotNotReady = errors.New(
	errors.ErrPermissionDenied,
	"authorizer not ready",
	"AUTHORIZER_NOT_READY",
)
