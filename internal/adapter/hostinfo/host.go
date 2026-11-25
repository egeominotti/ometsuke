// Package hostinfo reads the kernel Ometsuke runs on, which is the kernel
// Tetragon's programs run in: its release, its machine and whether it
// carries BTF type information, which Tetragon needs.
package hostinfo

import (
	"errors"
	"io/fs"

	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// Probe is the port.HostProbe of this system.
type Probe struct{}

// BTFOf is what the stat of the kernel's BTF file says: present without an
// error, missing only when the file does not exist, and not read on any
// other failure, such as a permission refused.
func BTFOf(statErr error) health.BTF {
	switch {
	case statErr == nil:
		return health.BTFPresent
	case errors.Is(statErr, fs.ErrNotExist):
		return health.BTFMissing
	}
	return health.BTFUnread
}
