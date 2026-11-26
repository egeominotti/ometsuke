package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"iter"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// auditLog is the port.AuditLog on the audit table. It has one statement
// that writes, an INSERT; the table's triggers refuse any other change.
type auditLog struct{ tx querier }

const auditColumns = `id, at, actor_kind, actor_name, verdict, action, subject, detail, reason, reason_source`

func (l auditLog) Append(ctx context.Context, r audit.Record) (audit.Record, error) {
	if err := r.Check(); err != nil {
		return audit.Record{}, err
	}
	err := l.tx.QueryRowContext(ctx, `INSERT INTO audit (at, actor_kind, actor_name, verdict, action, subject, detail, reason, reason_source)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
		r.At.UnixNano(), string(r.Actor.Kind), r.Actor.Name, string(r.Verdict), string(r.Action),
		r.Subject, r.Detail, r.Reason, string(r.Source)).Scan(&r.ID)
	if err != nil {
		return audit.Record{}, fmt.Errorf("append to the audit log: %w", err)
	}
	return r, nil
}

func (l auditLog) Newest(ctx context.Context, limit int) ([]audit.Record, error) {
	if limit < 1 {
		return nil, fmt.Errorf("%w: limit %d is below 1", errs.ErrInvalid, limit)
	}
	rows, err := l.tx.QueryContext(ctx, `SELECT `+auditColumns+` FROM audit ORDER BY at DESC, id DESC LIMIT ?`, limit)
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
	if err := rows.Scan(&r.ID, &at, &kind, &r.Actor.Name, &verdict, &action, &r.Subject, &r.Detail, &r.Reason, &source); err != nil {
		return audit.Record{}, fmt.Errorf("read an audit record: %w", err)
	}
	r.At = time.Unix(0, at).UTC()
	r.Actor.Kind, r.Verdict, r.Action, r.Source = audit.ActorKind(kind), audit.Verdict(verdict), audit.Action(action), audit.ReasonSource(source)
	return r, nil
}
