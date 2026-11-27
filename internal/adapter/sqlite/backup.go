package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	driver "modernc.org/sqlite"
)

// Backup publishes one independently readable SQLite database. The private
// staging directory shares a filesystem with dest, so link(2) publishes the
// finished file atomically and cannot replace an existing file or symlink.
func Backup(ctx context.Context, source, dest string, cold bool, onSnapshot func()) (err error) {
	st, err := os.Lstat(source)
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() {
		return errors.New("source ledger must be a regular file")
	}
	if err := newSnapshotPath(dest); err != nil {
		return err
	}
	parent := filepath.Dir(dest)
	dir, err := os.Open(parent)
	if err != nil {
		return err
	}
	defer dir.Close()
	stage, err := os.MkdirTemp(parent, ".ometsuke-backup-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(stage)) }()
	tmp := filepath.Join(stage, "ledger.db")
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_RDWR, fileMode)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := f.Chmod(fileMode); err != nil {
		return err
	}
	sourceDSN, err := backupSource(ctx, source, stage, cold)
	if err != nil {
		return err
	}
	if err := copyLedger(ctx, sourceDSN, tmp, onSnapshot); err != nil {
		return fmt.Errorf("snapshot source ledger: %w", err)
	}
	if err := checkSnapshot(ctx, tmp); err != nil {
		return fmt.Errorf("verify snapshot: %w", err)
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := newSnapshotPath(dest); err != nil {
		return err
	}
	if err := os.Link(tmp, dest); err != nil {
		return fmt.Errorf("publish snapshot: %w", err)
	}
	if err := dir.Sync(); err != nil {
		return fmt.Errorf("snapshot published but destination directory sync failed: %w", err)
	}
	return nil
}

func newSnapshotPath(path string) error {
	for _, suffix := range []string{"", "-wal", "-shm", "-journal"} {
		_, err := os.Lstat(path + suffix)
		if err == nil {
			return fmt.Errorf("snapshot path or SQLite sidecar already exists: %s", path+suffix)
		}
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

type onlineBackupSource interface {
	NewBackup(string) (*driver.Backup, error)
}

func copyLedger(ctx context.Context, sourceDSN, tmp string, onSnapshot func()) error {
	db, err := sql.Open("sqlite", sourceDSN)
	if err != nil {
		return err
	}
	defer db.Close()
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	tx, err := conn.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Establish a read snapshot before the first backup step. Writes by the
	// daemon can continue in WAL mode without restarting a long backup.
	var version int64
	if err := tx.QueryRowContext(ctx, "SELECT MAX(version) FROM schema_migrations").Scan(&version); err != nil {
		return fmt.Errorf("read Ometsuke ledger schema: %w", err)
	}
	if version < 1 {
		return errors.New("source has no initialized Ometsuke ledger")
	}
	// The SQLite snapshot now protects its WAL even if the writer exits.
	if onSnapshot != nil {
		onSnapshot()
	}
	return conn.Raw(func(raw any) (err error) {
		src, ok := raw.(onlineBackupSource)
		if !ok {
			return errors.New("SQLite driver lacks online backup support")
		}
		backup, err := src.NewBackup(dsn(tmp, "mode=rw"))
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, backup.Finish()) }()
		for ctx.Err() == nil {
			more, err := backup.Step(256)
			if err != nil || !more {
				return err
			}
		}
		return ctx.Err()
	})
}

func checkSnapshot(ctx context.Context, path string) error {
	// Inspect the published bytes in isolation. A successful read must not
	// depend on a WAL or create new SHM files alongside the snapshot.
	db, err := sql.Open("sqlite", dsn(path, "mode=ro&immutable=1&_pragma=trusted_schema(0)"))
	if err != nil {
		return err
	}
	defer db.Close()
	var result string
	if err := db.QueryRowContext(ctx, "PRAGMA integrity_check(1)").Scan(&result); err != nil {
		return err
	}
	if result != "ok" {
		return errors.New("SQLite integrity check reported an error")
	}
	return nil
}
