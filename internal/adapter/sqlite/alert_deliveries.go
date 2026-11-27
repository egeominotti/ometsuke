package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func (r alertRepo) DueChannel(ctx context.Context, c alert.Channel, now time.Time) (alert.Delivery, error) {
	const query = `SELECT a.id,a.kind,a.observed_at,d.state,d.attempts,d.next_attempt
		FROM alert_deliveries d JOIN alerts a ON a.id=d.alert_id
		WHERE d.channel=? AND d.state='pending' AND d.next_attempt<=?
		ORDER BY d.next_attempt,d.alert_id LIMIT 1`
	out := alert.Delivery{Channel: c}
	var at, next int64
	err := r.tx.QueryRowContext(ctx, query, c, nanos(now)).Scan(&out.ID, &out.Kind, &at, &out.State, &out.Attempts, &next)
	if errors.Is(err, sql.ErrNoRows) {
		return out, errs.ErrNotFound
	}
	out.ObservedAt = fromNanos(at)
	out.NextAttempt = fromNanos(next)
	return out, err
}

func (r alertRepo) EmailReceipt(ctx context.Context, id string) (alert.Receipt, error) {
	out := alert.Receipt{Channel: alert.Email}
	var next int64
	err := r.tx.QueryRowContext(ctx, `SELECT state,attempts,next_attempt,attempt_revision FROM alert_deliveries
		WHERE alert_id=? AND channel='email'`, id).Scan(&out.State, &out.Attempts, &next, &out.AttemptRevision)
	if errors.Is(err, sql.ErrNoRows) {
		return out, errs.ErrNotFound
	}
	out.NextAttempt = fromNanos(next)
	return out, err
}

const uncertainEmail = "d.channel='email' AND d.state='uncertain'"
const hasUncertainEmail = "SELECT EXISTS (SELECT 1 FROM alert_deliveries d WHERE " + uncertainEmail + ")"
const listUncertainEmails = `SELECT a.id,a.kind,a.observed_at,d.attempts,d.attempt_revision
	FROM alert_deliveries d JOIN alerts a ON a.id=d.alert_id
	WHERE ` + uncertainEmail + ` AND d.alert_id>? ORDER BY d.alert_id LIMIT ?`

func (r alertRepo) HasUncertainEmail(ctx context.Context) (bool, error) {
	var found bool
	err := r.tx.QueryRowContext(ctx, hasUncertainEmail).Scan(&found)
	return found, err
}

func (r alertRepo) UncertainEmails(ctx context.Context, after string, limit int) ([]alert.Record, error) {
	if limit < 1 {
		return nil, errs.ErrInvalid
	}
	rows, err := r.tx.QueryContext(ctx, listUncertainEmails, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var records []alert.Record
	for rows.Next() {
		var a alert.Record
		var at int64
		d := alert.Receipt{Channel: alert.Email, State: alert.Uncertain}
		if err := rows.Scan(&a.ID, &a.Kind, &at, &d.Attempts, &d.AttemptRevision); err != nil {
			return nil, err
		}
		a.ObservedAt = fromNanos(at)
		a.Deliveries = []alert.Receipt{d}
		records = append(records, a)
	}
	return records, rows.Err()
}

func (r alertRepo) UpdateReceipt(ctx context.Context, id string, before, after alert.Receipt) error {
	if before.Channel != after.Channel {
		return errs.ErrInvalid
	}
	res, err := r.tx.ExecContext(ctx, `UPDATE alert_deliveries SET state=?,attempts=?,next_attempt=?,attempt_revision=?
		WHERE alert_id=? AND channel=? AND state=? AND attempts=? AND attempt_revision=?`,
		after.State, after.Attempts, nanos(after.NextAttempt), after.AttemptRevision,
		id, before.Channel, before.State, before.Attempts, before.AttemptRevision)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n != 1 {
		return errs.ErrConflict
	}
	return err
}

func (r alertRepo) DisableChannel(ctx context.Context, c alert.Channel) error {
	_, err := r.tx.ExecContext(ctx, "UPDATE alert_deliveries SET state='disabled',next_attempt=0 WHERE channel=? AND state='pending'", c)
	return err
}

func (r alertRepo) loadDeliveries(ctx context.Context, records []alert.Record, limit int) error {
	if len(records) == 0 {
		return nil
	}
	const query = `SELECT alert_id,channel,state,attempts,next_attempt,attempt_revision FROM alert_deliveries
		WHERE alert_id IN (SELECT id FROM alerts ORDER BY ` + alertOrder + ` LIMIT ?)`
	rows, err := r.tx.QueryContext(ctx, query, limit)
	if err != nil {
		return err
	}
	defer rows.Close()
	byID := make(map[string]*alert.Record, len(records))
	for i := range records {
		byID[records[i].ID] = &records[i]
	}
	for rows.Next() {
		var id string
		var d alert.Receipt
		var next int64
		if err := rows.Scan(&id, &d.Channel, &d.State, &d.Attempts, &next, &d.AttemptRevision); err != nil {
			return err
		}
		d.NextAttempt = fromNanos(next)
		r := byID[id]
		r.Deliveries = append(r.Deliveries, d)
	}
	for i := range records {
		records[i].CompleteReceipts()
	}
	return rows.Err()
}
