// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package projection

import (
	"errors"
)

// ErrSnapshotNotReady indicates that the projection snapshot
// has not been initialized yet.
var ErrSnapshotNotReady = errors.New("policies projection snapshot not ready")
