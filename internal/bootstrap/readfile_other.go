//go:build !linux && !darwin

package bootstrap

import (
	"io/fs"
	"os"
)

// openNoFollow is os.Open where O_NOFOLLOW is not wired up: ometsuke ships for
// Linux and macOS only, and there it refuses a link it did not state.
func openNoFollow(path string) (*os.File, error) { return os.Open(path) }

// checkOwner accepts every file where ownership is not a uid.
func checkOwner(string, fs.FileInfo, int) error { return nil }
