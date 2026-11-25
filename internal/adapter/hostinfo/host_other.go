//go:build !linux

package hostinfo

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// Host knows nothing off Linux: Tetragon runs on Linux only.
func (Probe) Host(context.Context) health.Host { return health.Host{} }
