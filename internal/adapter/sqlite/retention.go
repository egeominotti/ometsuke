package sqlite

import (
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// PruneResult summarizes one ledger retention pruning and optional archive run.
type PruneResult struct {
	Cutoff        time.Time `json:"cutoff"`
	ArchivedCount int64     `json:"archived_count"`
	DeletedCount  int64     `json:"deleted_count"`
	ArchivePath   string    `json:"archive_path,omitempty"`
}

// PruneLedgerBefore exports ledger entries older than cutoff to an optional 0600 .ndjson.gz file
// and atomically deletes them along with their entry_density_30s rollup buckets.
// The append-only audit log is never pruned.
func (s *Store) PruneLedgerBefore(ctx context.Context, cutoff time.Time, archivePath string) (PruneResult, error) {
	cutoff = cutoff.UTC()
	res := PruneResult{Cutoff: cutoff, ArchivePath: archivePath}
	cutoffNs := cutoff.UnixNano()

	if archivePath != "" {
		if _, err := os.Stat(archivePath); err == nil {
			return PruneResult{}, fmt.Errorf("create ledger archive %s: %w", archivePath, os.ErrExist)
		}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return PruneResult{}, fmt.Errorf("begin prune tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var tmpArchive string
	defer func() {
		if tmpArchive != "" {
			_ = os.Remove(tmpArchive)
		}
	}()

	if archivePath != "" {
		count, tmpPath, aerr := writePruneArchive(ctx, tx, cutoffNs, filepath.Dir(archivePath))
		if aerr != nil {
			return PruneResult{}, aerr
		}
		tmpArchive = tmpPath
		res.ArchivedCount = count
	}

	delRes, err := tx.ExecContext(ctx, `DELETE FROM entries WHERE at < ?`, cutoffNs)
	if err != nil {
		return PruneResult{}, fmt.Errorf("prune entries: %w", err)
	}
	res.DeletedCount, _ = delRes.RowsAffected()

	if res.DeletedCount > 0 {
		if err := pruneDensityRollup(ctx, tx, cutoffNs); err != nil {
			return PruneResult{}, err
		}
	}

	if archivePath != "" {
		if err := os.Link(tmpArchive, archivePath); err != nil {
			return PruneResult{}, fmt.Errorf("publish ledger archive %s: %w", archivePath, err)
		}
		_ = os.Remove(tmpArchive)
		tmpArchive = ""
	}

	if err := tx.Commit(); err != nil {
		return PruneResult{}, fmt.Errorf("commit prune tx: %w", err)
	}
	if res.DeletedCount > 0 {
		_, _ = s.db.ExecContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`)
		s.wal.committed()
	}
	return res, nil
}

func writePruneArchive(ctx context.Context, tx *sql.Tx, cutoffNs int64, dir string) (int64, string, error) {
	f, err := os.CreateTemp(dir, ".ometsuke-archive-*.ndjson.gz")
	if err != nil {
		return 0, "", fmt.Errorf("create temp ledger archive: %w", err)
	}
	tmpPath := f.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if err := f.Chmod(0o600); err != nil {
		_ = f.Close()
		return 0, "", err
	}
	gz := gzip.NewWriter(f)
	enc := json.NewEncoder(gz)

	rows, err := tx.QueryContext(ctx,
		`SELECT id, at, kind, severity, hook, policy, proc_exec_id, proc_pid, proc_binary, proc_args, container_id, args, action
		 FROM entries WHERE at < ? ORDER BY at ASC, id ASC`, cutoffNs)
	if err != nil {
		_ = gz.Close()
		_ = f.Close()
		return 0, "", fmt.Errorf("read entries for archive: %w", err)
	}
	var count int64
	for rows.Next() {
		var (
			id, kind, hook, pol, execID, bin, procArgs, cid, args, action string
			at, sev, pid                                                  int64
		)
		if err := rows.Scan(&id, &at, &kind, &sev, &hook, &pol, &execID, &pid, &bin, &procArgs, &cid, &args, &action); err != nil {
			rows.Close()
			_ = gz.Close()
			_ = f.Close()
			return 0, "", err
		}
		rec := map[string]any{
			"id": id, "at": time.Unix(0, at).UTC().Format(time.RFC3339Nano),
			"kind": kind, "severity": sev, "hook": hook, "policy": pol,
			"exec_id": execID, "pid": pid, "binary": bin, "proc_args": procArgs,
			"container_id": cid, "args": args, "action": action,
		}
		if err := enc.Encode(rec); err != nil {
			rows.Close()
			_ = gz.Close()
			_ = f.Close()
			return 0, "", err
		}
		count++
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		_ = gz.Close()
		_ = f.Close()
		return 0, "", err
	}
	rows.Close()
	if err := gz.Close(); err != nil {
		_ = f.Close()
		return 0, "", fmt.Errorf("flush ledger archive: %w", err)
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return 0, "", fmt.Errorf("sync ledger archive: %w", err)
	}
	if err := f.Close(); err != nil {
		return 0, "", err
	}
	cleanup = false
	return count, tmpPath, nil
}

func pruneDensityRollup(ctx context.Context, tx *sql.Tx, cutoffNs int64) error {
	slot := densitySlot(cutoffNs)
	if _, err := tx.ExecContext(ctx, `DELETE FROM entry_density_30s WHERE slot < ?`, slot); err != nil {
		return fmt.Errorf("prune entry_density_30s: %w", err)
	}
	if densitySlotAligned(cutoffNs) {
		return nil
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM entry_density_30s WHERE slot = ?`, slot); err != nil {
		return fmt.Errorf("reset straddling density slot: %w", err)
	}
	lo := slot * densitySlotNanos
	hi := (slot + 1) * densitySlotNanos
	_, err := tx.ExecContext(ctx, `
		INSERT INTO entry_density_30s (slot, severity, n)
		SELECT ?, severity, COUNT(*) FROM entries
		WHERE at >= ? AND at < ?
		GROUP BY severity
	`, slot, lo, hi)
	if err != nil {
		return fmt.Errorf("recompute straddling density slot: %w", err)
	}
	return nil
}
