package bootstrap

import (
	"context"
	"errors"
	"path/filepath"
	"sync"

	"github.com/egeominotti/ometsuke/internal/adapter/sqlite"
)

const ledgerName = "ometsuke.db"

// BackupLedger snapshots only the ledger. It runs independently of daemon
// configuration, credentials and kernel controls.
func BackupLedger(ctx context.Context, dataDir, out string) error {
	if dataDir == "" || out == "" {
		return errors.New("supply the source data directory and a new snapshot path")
	}
	data, err := filepath.Abs(dataDir)
	if err != nil {
		return err
	}
	dest, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	if rel, err := filepath.Rel(data, dest); err == nil && filepath.IsLocal(rel) {
		return errBackupInside
	}
	data, err = filepath.EvalSymlinks(data)
	if err != nil {
		return err
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(dest))
	if err != nil {
		return err
	}
	dest = filepath.Join(parent, filepath.Base(dest))
	if err := checkBackupDestination(ctx, data, parent); err != nil {
		return err
	}
	cold, release, err := guardBackupSource(ctx, data)
	if err != nil {
		return err
	}
	releaseOnce := sync.OnceFunc(func() { _ = release() })
	defer releaseOnce()
	var onSnapshot func()
	if !cold {
		onSnapshot = releaseOnce
	}
	return sqlite.Backup(ctx, filepath.Join(data, ledgerName), dest, cold, onSnapshot)
}
