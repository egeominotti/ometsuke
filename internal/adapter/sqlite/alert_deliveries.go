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

func (r alertRepo) SettleChannel(ctx context.Context, d alert.Delivery) error {
	res, err := r.tx.ExecContext(ctx, `UPDATE alert_deliveries SET state=?,attempts=?,next_attempt=?
		WHERE alert_id=? AND channel=? AND state='pending' AND attempts=?`,
		d.State, d.Attempts, nanos(d.NextAttempt), d.ID, d.Channel, d.Attempts-1)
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
	const query = `SELECT alert_id,channel,state,attempts,next_attempt FROM alert_deliveries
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
		if err := rows.Scan(&id, &d.Channel, &d.State, &d.Attempts, &next); err != nil {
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
