package sqlite

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"os"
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
// and then deletes them from the local SQLite database. The append-only audit log is never pruned.
func (s *Store) PruneLedgerBefore(ctx context.Context, cutoff time.Time, archivePath string) (PruneResult, error) {
	cutoff = cutoff.UTC()
	res := PruneResult{Cutoff: cutoff, ArchivePath: archivePath}
	cutoffNs := cutoff.UnixNano()

	if archivePath != "" {
		f, err := os.OpenFile(archivePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil {
			return PruneResult{}, fmt.Errorf("create ledger archive %s: %w", archivePath, err)
		}
		gz := gzip.NewWriter(f)
		enc := json.NewEncoder(gz)

		rows, err := s.reads.QueryContext(ctx,
			`SELECT id, at, kind, severity, hook, policy, proc_exec_id, proc_pid, proc_binary, proc_args, container_id, args, action
			 FROM entries WHERE at < ? ORDER BY at ASC, id ASC`, cutoffNs)
		if err != nil {
			_ = gz.Close()
			_ = f.Close()
			return PruneResult{}, fmt.Errorf("read entries for archive: %w", err)
		}
		for rows.Next() {
			var (
				id, kind, hook, pol, execID, bin, procArgs, cid, args, action string
				at, sev, pid                                                  int64
			)
			if err := rows.Scan(&id, &at, &kind, &sev, &hook, &pol, &execID, &pid, &bin, &procArgs, &cid, &args, &action); err != nil {
				rows.Close()
				_ = gz.Close()
				_ = f.Close()
				return PruneResult{}, err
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
				return PruneResult{}, err
			}
			res.ArchivedCount++
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			_ = gz.Close()
			_ = f.Close()
			return PruneResult{}, err
		}
		rows.Close()
		if err := gz.Close(); err != nil {
			_ = f.Close()
			return PruneResult{}, fmt.Errorf("flush ledger archive: %w", err)
		}
		if err := f.Sync(); err != nil {
			_ = f.Close()
			return PruneResult{}, fmt.Errorf("sync ledger archive: %w", err)
		}
		if err := f.Close(); err != nil {
			return PruneResult{}, err
		}
	}

	delRes, err := s.db.ExecContext(ctx, `DELETE FROM entries WHERE at < ?`, cutoffNs)
	if err != nil {
		return res, fmt.Errorf("prune entries: %w", err)
	}
	res.DeletedCount, _ = delRes.RowsAffected()
	if res.DeletedCount > 0 {
		_, _ = s.db.ExecContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`)
		s.wal.committed()
	}
	return res, nil
}
