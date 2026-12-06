//go:build linux

package hostinfo

import (
	"context"
	"os"
	"strconv"
	"syscall"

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

func fileIdentity(info os.FileInfo) string {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return ""
	}
	return strconv.FormatUint(uint64(st.Dev), 16) + ":" + strconv.FormatUint(st.Ino, 16)
}
