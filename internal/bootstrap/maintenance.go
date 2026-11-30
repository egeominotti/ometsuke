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

// VerifyAudit opens the ledger database in dataDir and cryptographically verifies its audit hash chain.
func VerifyAudit(ctx context.Context, dataDir string) (audit.ChainReport, error) {
	path := filepath.Join(dataDir, ledgerName)
	if _, err := os.Stat(path); err != nil {
		return audit.ChainReport{}, fmt.Errorf("ledger database not found at %s: %w", path, err)
	}
	store, err := sqlite.Open(path, nil)
	if err != nil {
		return audit.ChainReport{}, fmt.Errorf("open ledger %s: %w", path, err)
	}
	defer store.Close()
	return store.VerifyAuditChain(ctx)
}

// PruneLedger archives (optionally) and prunes ledger entries older than olderThan in dataDir.
func PruneLedger(ctx context.Context, dataDir string, olderThan time.Duration, archivePath string) (sqlite.PruneResult, error) {
	if olderThan <= 0 {
		return sqlite.PruneResult{}, fmt.Errorf("older-than duration must be positive")
	}
	path := filepath.Join(dataDir, ledgerName)
	if _, err := os.Stat(path); err != nil {
		return sqlite.PruneResult{}, fmt.Errorf("ledger database not found at %s: %w", path, err)
	}
	store, err := sqlite.Open(path, nil)
	if err != nil {
		return sqlite.PruneResult{}, fmt.Errorf("open ledger %s: %w", path, err)
	}
	defer store.Close()
	cutoff := time.Now().UTC().Add(-olderThan)
	return store.PruneLedgerBefore(ctx, cutoff, archivePath)
}
