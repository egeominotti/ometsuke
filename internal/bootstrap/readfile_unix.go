//go:build linux || darwin

package bootstrap

import (
	"fmt"
	"io/fs"
	"os"
	"syscall"
)

// openNoFollow opens path for reading, refusing a symbolic link in its last
// element and never blocking on a pipe swapped in after it was stated.
func openNoFollow(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
}

// checkOwner accepts a file that belongs to the account euid or to root: a
// config file someone else owns could have been written by them.
func checkOwner(path string, info fs.FileInfo, euid int) error {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return fmt.Errorf("cannot tell who owns %s", path)
	}
	if st.Uid == 0 || int64(st.Uid) == int64(euid) {
		return nil
	}
	return fmt.Errorf("%s is owned by another account: it must belong to the account that runs Ometsuke, or to root", path)
}
