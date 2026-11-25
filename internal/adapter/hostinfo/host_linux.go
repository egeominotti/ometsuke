//go:build linux

package hostinfo

import (
	"context"
	"os"

	"golang.org/x/sys/unix"

	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// btfPath is where a kernel built with BTF exposes its type information.
const btfPath = "/sys/kernel/btf/vmlinux"

// Host reads uname and looks for the kernel's BTF. A uname that fails
// leaves the host unknown.
func (Probe) Host(context.Context) health.Host {
	var u unix.Utsname
	if err := unix.Uname(&u); err != nil {
		return health.Host{}
	}
	_, err := os.Stat(btfPath)
	return health.Host{
		Release: unix.ByteSliceToString(u.Release[:]),
		Arch:    unix.ByteSliceToString(u.Machine[:]),
		BTF:     BTFOf(err),
		Known:   true,
	}
}
