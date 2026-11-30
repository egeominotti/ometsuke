package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"iter"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// auditLog is the port.AuditLog on the audit table. It has one statement
// that writes, an INSERT; the table's triggers refuse any other change.
type auditLog struct{ tx querier }

const auditColumns = `id, at, actor_kind, actor_name, verdict, action, subject, detail, reason, reason_source, prev_hash, row_hash`

// A tuple comparison seeks only by timestamp here because id aliases rowid.
// The two disjoint ranges also seek by ID within a group of equal timestamps.
const exportAfter = `SELECT ` + auditColumns + ` FROM audit WHERE at = ?2 AND id > ?3 AND id <= ?1
	UNION ALL SELECT ` + auditColumns + ` FROM audit WHERE at > ?2 AND id <= ?1
	ORDER BY at, id LIMIT ?4`

func (l auditLog) Append(ctx context.Context, r audit.Record) (audit.Record, error) {
	if err := r.Check(); err != nil {
		return audit.Record{}, err
	}
	prev := audit.GenesisHash
	var lastHash string
	err := l.tx.QueryRowContext(ctx, `SELECT row_hash FROM audit ORDER BY id DESC LIMIT 1`).Scan(&lastHash)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return audit.Record{}, fmt.Errorf("read latest audit hash: %w", err)
	}
	if err == nil && lastHash != "" {
		prev = lastHash
	}
	r.PrevHash = prev
	r.RowHash = audit.ComputeHash(prev, r)
	err = l.tx.QueryRowContext(ctx, `INSERT INTO audit (at, actor_kind, actor_name, verdict, action, subject, detail, reason, reason_source, prev_hash, row_hash)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
		r.At.UnixNano(), string(r.Actor.Kind), r.Actor.Name, string(r.Verdict), string(r.Action),
		r.Subject, r.Detail, r.Reason, string(r.Source), r.PrevHash, r.RowHash).Scan(&r.ID)
	if err != nil {
		return audit.Record{}, fmt.Errorf("append to the audit log: %w", err)
	}
	return r, nil
}

func (l auditLog) Newest(ctx context.Context, limit int) ([]audit.Record, error) {
	if limit < 1 {
		return nil, fmt.Errorf("%w: limit %d is below 1", errs.ErrInvalid, limit)
	}
	return l.records(ctx, `SELECT `+auditColumns+` FROM audit ORDER BY at DESC, id DESC LIMIT ?`, limit)
}

func (l auditLog) LastID(ctx context.Context) (int64, error) {
	var id int64
	err := l.tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(id), 0) FROM audit`).Scan(&id)
	return id, err
}

func (l auditLog) ExportPage(ctx context.Context, through int64, after *audit.Record, limit int) ([]audit.Record, error) {
	if limit < 1 {
		return nil, fmt.Errorf("%w: limit %d is below 1", errs.ErrInvalid, limit)
	}
	if after == nil {
		return l.records(ctx, `SELECT `+auditColumns+` FROM audit WHERE id <= ? ORDER BY at, id LIMIT ?`, through, limit)
	}
	return l.records(ctx, exportAfter, through, after.At.UnixNano(), after.ID, limit)
}

// VerifyAuditChain streams the audit log in ascending ID order and verifies its SHA-256 hash chain in O(1) memory.
func (s *Store) VerifyAuditChain(ctx context.Context) (audit.ChainReport, error) {
	return verifyAuditChainDB(ctx, s.reads)
}

// VerifyAuditChainFile opens path read-only (no migrations or writer lock) and verifies its audit hash chain.
func VerifyAuditChainFile(ctx context.Context, path string) (audit.ChainReport, error) {
	db, err := sql.Open("sqlite", dsn(path, readerPragmas))
	if err != nil {
		return audit.ChainReport{}, fmt.Errorf("open audit ledger %s: %w", path, err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	return verifyAuditChainDB(ctx, db)
}

func verifyAuditChainDB(ctx context.Context, db *sql.DB) (audit.ChainReport, error) {
	rows, err := db.QueryContext(ctx, `SELECT `+auditColumns+` FROM audit ORDER BY id ASC`)
	if err != nil {
		return audit.ChainReport{}, fmt.Errorf("verify audit chain: %w", err)
	}
	defer rows.Close()
	v := audit.NewChainVerifier()
	for rows.Next() {
		r, err := scanRecord(rows)
		if err != nil {
			return audit.ChainReport{}, err
		}
		if !v.Feed(r) {
			return v.Report(), nil
		}
	}
	if err := rows.Err(); err != nil {
		return audit.ChainReport{}, fmt.Errorf("verify audit chain: %w", err)
	}
	return v.Report(), nil
}

func (l auditLog) records(ctx context.Context, query string, args ...any) ([]audit.Record, error) {
	rows, err := l.tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("read the audit log: %w", err)
	}
	defer rows.Close()
	var out []audit.Record
	for rows.Next() {
		r, err := scanRecord(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read the audit log: %w", err)
	}
	return out, nil
}

// All reads the records one at a time from one query, so a long log is
// never held in memory; SQLite walks the (at, id) index.
func (l auditLog) All(ctx context.Context) iter.Seq2[audit.Record, error] {
	return func(yield func(audit.Record, error) bool) {
		rows, err := l.tx.QueryContext(ctx, `SELECT `+auditColumns+` FROM audit ORDER BY at, id`)
		if err != nil {
			yield(audit.Record{}, fmt.Errorf("read the audit log: %w", err))
			return
		}
		defer rows.Close()
		for rows.Next() {
			r, err := scanRecord(rows)
			if !yield(r, err) || err != nil {
				return
			}
		}
		if err := rows.Err(); err != nil {
			yield(audit.Record{}, fmt.Errorf("read the audit log: %w", err))
		}
	}
}

func scanRecord(rows *sql.Rows) (audit.Record, error) {
	var (
		r                             audit.Record
		at                            int64
		kind, verdict, action, source string
	)
	if err := rows.Scan(&r.ID, &at, &kind, &r.Actor.Name, &verdict, &action, &r.Subject, &r.Detail, &r.Reason, &source, &r.PrevHash, &r.RowHash); err != nil {
		return audit.Record{}, fmt.Errorf("read an audit record: %w", err)
	}
	r.At = time.Unix(0, at).UTC()
	r.Actor.Kind, r.Verdict, r.Action, r.Source = audit.ActorKind(kind), audit.Verdict(verdict), audit.Action(action), audit.ReasonSource(source)
	return r, nil
}
