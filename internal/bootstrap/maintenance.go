package bootstrap

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/sqlite"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
)

// VerifyAudit opens the ledger database in dataDir read-only and verifies its audit hash chain.
func VerifyAudit(ctx context.Context, dataDir string) (audit.ChainReport, error) {
	path := filepath.Join(dataDir, ledgerName)
	if _, err := os.Stat(path); err != nil {
		return audit.ChainReport{}, fmt.Errorf("ledger database not found at %s: %w", path, err)
	}
	return sqlite.VerifyAuditChainFile(ctx, path)
}

// PruneLedger archives (optionally) and prunes ledger entries older than olderThan in dataDir.
// It acquires the daemon writer locks so offline pruning cannot race a live daemon or cold backup.
func PruneLedger(ctx context.Context, dataDir string, olderThan time.Duration, archivePath string) (sqlite.PruneResult, error) {
	if olderThan <= 0 {
		return sqlite.PruneResult{}, fmt.Errorf("older-than duration must be positive")
	}
	path := filepath.Join(dataDir, ledgerName)
	if _, err := os.Stat(path); err != nil {
		return sqlite.PruneResult{}, fmt.Errorf("ledger database not found at %s: %w", path, err)
	}
	unlock, err := lockDataDir(dataDir)
	if err != nil {
		return sqlite.PruneResult{}, err
	}
	defer unlock()
	store, closeStore, err := openDaemonLedger(dataDir, nil)
	if err != nil {
		return sqlite.PruneResult{}, fmt.Errorf("open ledger %s: %w", path, err)
	}
	defer closeStore()
	cutoff := time.Now().UTC().Add(-olderThan)
	return store.PruneLedgerBefore(ctx, cutoff, archivePath)
}
