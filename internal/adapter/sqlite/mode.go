package sqlite

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// fileMode is the mode of the database and its -wal and -shm files: the
// ledger holds real events, which can carry secrets.
const fileMode = 0o600

// createOwnerOnly creates the database file with fileMode if it is missing
// and sets fileMode on it either way, so it never depends on the umask or
// on what was there before. SQLite then gives the -wal and -shm files it
// creates the mode of the database file.
func createOwnerOnly(path string) error {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, fileMode)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	return os.Chmod(path, fileMode)
}

// restrictFiles sets fileMode on the database and on its -wal and -shm
// files, which may have been left by an earlier run with another mode.
func restrictFiles(path string) error {
	for _, f := range []string{path, path + "-wal", path + "-shm"} {
		if err := os.Chmod(f, fileMode); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("restrict %s: %w", f, err)
		}
	}
	return nil
}
