//go:build !linux && !darwin

package bootstrap

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"

	"github.com/egeominotti/ometsuke/internal/adapter/sqlite"
)

func guardBackupSource(context.Context, string) (bool, func() error, error) {
	return false, nil, errors.New("ledger backup requires Linux or macOS file locking")
}

func openDaemonLedger(dir string, log *slog.Logger) (*sqlite.Store, func() error, error) {
	store, err := sqlite.Open(filepath.Join(dir, ledgerName), log)
	if err != nil {
		return nil, nil, err
	}
	return store, store.Close, nil
}
