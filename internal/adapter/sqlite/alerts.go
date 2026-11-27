package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type alertRepo struct{ tx querier }

func (r alertRepo) Peer(ctx context.Context, e ledger.Entry) (ledger.Entry, error) {
	const selectPeer = "SELECT " + entryColumns + " FROM entries WHERE node=? AND proc_exec_id=? AND proc_binary=? AND (proc_binary GLOB '/tmp/*' OR proc_binary GLOB '/var/tmp/*' OR proc_binary GLOB '/dev/shm/*') AND "
	const newest = " ORDER BY at DESC,id DESC"
	var filter string
	switch ledger.SignalCandidate(e) {
	case ledger.SignalTemporaryExec:
		filter = "kind='kprobe' AND hook='tcp_connect' AND at>?"
	case ledger.SignalTemporaryTCP:
		filter = "kind='exec' AND at<?"
	default:
		return ledger.Entry{}, errs.ErrNotFound
	}
	rows, err := r.tx.QueryContext(ctx, selectPeer+filter+newest, e.Node, e.Process.ExecID, e.Process.Binary, nanos(e.At))
	if err != nil {
		return ledger.Entry{}, err
	}
	defer rows.Close()
	var sc entryScanner
	sc.init()
	for rows.Next() {
		candidate, err := sc.scan(rows)
		if err != nil {
			return candidate, err
		}
		if ledger.SignalCandidate(candidate) != "" {
			return candidate, nil
		}
	}
	if err := rows.Err(); err != nil {
		return ledger.Entry{}, err
	}
	return ledger.Entry{}, errs.ErrNotFound
}

const alertColumns = "id,kind,observed_at,evidence,state,attempts,next_attempt,egress"

func (r alertRepo) Add(ctx context.Context, a alert.Record) error {
	evidence, err := toJSON(a.EvidenceIDs)
	if err != nil {
		return err
	}
	var extra, recent any
	if a.Egress != nil {
		old, err := scanAlert(r.tx.QueryRowContext(ctx, "SELECT "+alertColumns+" FROM alerts WHERE id=?", a.ID))
		if err != nil && !errors.Is(err, errs.ErrNotFound) {
			return err
		}
		if err == nil && old.Egress != nil {
			merged := old.MergeEgress(a)
			b, err := json.Marshal(merged.Egress)
			if err != nil {
				return err
			}
			_, err = r.tx.ExecContext(ctx, "UPDATE alerts SET egress=?,kind=?,observed_at=?,egress_last=? WHERE id=?", string(b), string(merged.Kind), nanos(merged.ObservedAt), nanos(merged.Latest()), a.ID)
			return err
		}
		b, err := json.Marshal(a.Egress)
		if err != nil {
			return err
		}
		extra = string(b)
		recent = nanos(a.Latest())
	}
	result, err := r.tx.ExecContext(ctx, "INSERT INTO alerts ("+alertColumns+",egress_last) VALUES (?,?,?,?,?,?,?,?,?) ON CONFLICT(id) DO NOTHING", a.ID, string(a.Kind), nanos(a.ObservedAt), evidence, string(a.State), a.Attempts, nanos(a.NextAttempt), extra, recent)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil || count == 0 {
		return err
	}
	for _, d := range a.Deliveries {
		_, err := r.tx.ExecContext(ctx, "INSERT INTO alert_deliveries(alert_id,channel,state,attempts,next_attempt,attempt_revision) VALUES(?,?,?,?,?,?)", a.ID, d.Channel, d.State, d.Attempts, nanos(d.NextAttempt), d.AttemptRevision)
		if err != nil {
			return err
		}
	}
	return err
}
func scanAlert(s scanner) (alert.Record, error) {
	var a alert.Record
	var observed, next int64
	var evidence string
	var extra sql.NullString
	err := s.Scan(&a.ID, &a.Kind, &observed, &evidence, &a.State, &a.Attempts, &next, &extra)
	if errors.Is(err, sql.ErrNoRows) {
		return a, errs.ErrNotFound
	}
	if err != nil {
		return a, err
	}
	if extra.Valid {
		if err := json.Unmarshal([]byte(extra.String), &a.Egress); err != nil {
			return a, err
		}
	}
	a.ObservedAt, a.NextAttempt = fromNanos(observed), fromNanos(next)
	a.EvidenceIDs, err = fromJSON[ledger.EntryID](evidence)
	return a, err
}

const alertOrder = "COALESCE(egress_last,observed_at) DESC,id DESC"

func (r alertRepo) Newest(ctx context.Context, limit int) ([]alert.Record, error) {
	if limit < 1 {
		return nil, errs.ErrInvalid
	}
	rows, err := r.tx.QueryContext(ctx, "SELECT "+alertColumns+" FROM alerts ORDER BY "+alertOrder+" LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var records []alert.Record
	for rows.Next() {
		a, err := scanAlert(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return records, r.loadDeliveries(ctx, records, limit)
}
func (r alertRepo) Due(ctx context.Context, at time.Time) (alert.Record, error) {
	return scanAlert(r.tx.QueryRowContext(ctx, "SELECT "+alertColumns+" FROM alerts WHERE state='pending' AND next_attempt<=? ORDER BY next_attempt,observed_at,id LIMIT 1", nanos(at)))
}
func (r alertRepo) Settle(ctx context.Context, a alert.Record) error {
	res, err := r.tx.ExecContext(ctx, "UPDATE alerts SET state=?, attempts=?, next_attempt=? WHERE id=? AND state='pending'", a.State, a.Attempts, nanos(a.NextAttempt), a.ID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n != 1 {
		return errs.ErrConflict
	}
	return err
}
func (r alertRepo) DisablePending(ctx context.Context) error {
	_, err := r.tx.ExecContext(ctx, "UPDATE alerts SET state='disabled',next_attempt=0 WHERE state='pending'")
	return err
}
