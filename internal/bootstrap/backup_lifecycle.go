//go:build linux || darwin

package bootstrap

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"syscall"

	"github.com/egeominotti/ometsuke/internal/adapter/sqlite"
)

const ledgerProtocol = "ometsuke.ledger.lock"

func flock(f *os.File, operation int) error {
	for {
		err := syscall.Flock(int(f.Fd()), operation)
		if !errors.Is(err, syscall.EINTR) {
			return err
		}
	}
}

// Writers and live handoffs share the historical lock. The directory
// lock serializes opening/closing SQLite with acquiring a reader snapshot.
// The second file elects a single writer and proves that it participates.
func openDaemonLedger(dir string, log *slog.Logger) (store *sqlite.Store, closeStore func() error, err error) {
	barrier, err := os.Open(dir)
	if err != nil {
		return nil, nil, err
	}
	defer func() {
		if err != nil {
			barrier.Close()
		}
	}()
	if err := flock(barrier, syscall.LOCK_EX); err != nil {
		return nil, nil, err
	}
	proof, err := os.OpenFile(filepath.Join(dir, ledgerProtocol), os.O_RDONLY|os.O_CREATE|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0600)
	if err != nil {
		return nil, nil, err
	}
	defer func() {
		if err != nil {
			proof.Close()
		}
	}()
	st, err := proof.Stat()
	if err != nil {
		return nil, nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, nil, errors.New("ledger coordination file must be a regular file")
	}
	if err := flock(proof, syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, nil, fmt.Errorf("another ometsuke is already using the data directory %s", dir)
		}
		return nil, nil, fmt.Errorf("lock ledger coordination file: %w", err)
	}
	store, err = sqlite.Open(filepath.Join(dir, ledgerName), log)
	if err != nil {
		return nil, nil, err
	}
	if err := flock(barrier, syscall.LOCK_UN); err != nil {
		return nil, nil, errors.Join(err, store.Close())
	}
	return store, func() error {
		lockErr := flock(barrier, syscall.LOCK_EX)
		return errors.Join(lockErr, store.Close(), proof.Close(), barrier.Close())
	}, nil
}
