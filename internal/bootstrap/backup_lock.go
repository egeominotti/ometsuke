//go:build linux || darwin

package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// Offline reads exclude every writer. Online handoffs share the historical
// lock so a legacy writer cannot start, even if the current writer crashes.
func guardBackupSource(ctx context.Context, dir string) (cold bool, release func() error, err error) {
	f, err := openNoFollow(filepath.Join(dir, lockName))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil, errors.New("source data directory has no Ometsuke lock file; select an initialized Ometsuke data directory")
	}
	if err != nil {
		return false, nil, err
	}
	defer func() {
		if err != nil {
			f.Close()
		}
	}()
	st, err := f.Stat()
	if err != nil {
		return false, nil, err
	}
	if !st.Mode().IsRegular() {
		return false, nil, errors.New("source data directory lock must be a regular file")
	}
	for ctx.Err() == nil {
		err := flock(f, syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return true, f.Close, nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) {
			return false, nil, fmt.Errorf("lock offline ledger: %w", err)
		}
		if err := flock(f, syscall.LOCK_SH|syscall.LOCK_NB); err != nil {
			if errors.Is(err, syscall.EWOULDBLOCK) {
				return false, nil, errors.New("an offline backup or an older writer owns the data directory; retry after it stops")
			}
			return false, nil, err
		}
		barrier, err := acquireLiveBackup(dir)
		if err != nil {
			return false, nil, err
		}
		if barrier != nil {
			return false, func() error { return errors.Join(barrier.Close(), f.Close()) }, nil
		}
		if err := flock(f, syscall.LOCK_UN); err != nil {
			return false, nil, err
		}
		select {
		case <-ctx.Done():
		case <-time.After(50 * time.Millisecond):
		}
	}
	return false, nil, fmt.Errorf("waiting for source ledger: %w", ctx.Err())
}

// A nil barrier means startup or shutdown is in flight. Check the legacy
// lock again on the next iteration, allowing a new writer generation to win.
func acquireLiveBackup(dir string) (*os.File, error) {
	f, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	keep := false
	defer func() {
		if !keep {
			f.Close()
		}
	}()
	if err := flock(f, syscall.LOCK_SH|syscall.LOCK_NB); err != nil {
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, nil
		}
		return nil, err
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		st, err := os.Lstat(filepath.Join(dir, ledgerName+suffix))
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		if !st.Mode().IsRegular() {
			return nil, fmt.Errorf("SQLite %s must be a regular file", suffix)
		}
	}
	proof, err := openNoFollow(filepath.Join(dir, ledgerProtocol))

	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer proof.Close()
	st, err := proof.Stat()
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, errors.New("ledger coordination file must be a regular file")
	}
	if err := flock(proof, syscall.LOCK_SH|syscall.LOCK_NB); !errors.Is(err, syscall.EWOULDBLOCK) {
		if err == nil {
			return nil, nil
		}
		return nil, err
	}
	keep = true
	return f, nil
}
