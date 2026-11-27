package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type explanationRepo repos

func (r explanationRepo) PutCase(ctx context.Context, id int, state string, e casework.Explanation) error {
	data, err := json.Marshal(e)
	if err != nil {
		return err
	}
	_, err = r.tx.ExecContext(ctx, `INSERT INTO explanations(case_id,state,explanation) VALUES(?,?,?)
 ON CONFLICT(case_id) DO UPDATE SET state=excluded.state,explanation=excluded.explanation`, id, state, string(data))
	return err
}
func (r explanationRepo) Case(ctx context.Context, id int) (string, casework.Explanation, error) {
	var state string
	var raw []byte
	var e casework.Explanation
	err := r.tx.QueryRowContext(ctx, "SELECT state,explanation FROM explanations WHERE case_id=?", id).Scan(&state, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		err = errs.ErrNotFound
	}
	if err == nil {
		err = json.Unmarshal(raw, &e)
	}
	return state, e, err
}
func (r explanationRepo) Writing(ctx context.Context, after, limit int) ([]int, error) {
	rows, err := r.tx.QueryContext(ctx, "SELECT case_id FROM explanations WHERE state='writing' AND case_id>? ORDER BY case_id LIMIT ?", after, max(0, limit))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
func (r explanationRepo) AddAnswer(ctx context.Context, id int, q string, claims []casework.Claim, at time.Time) error {
	raw, err := json.Marshal(claims)
	if err != nil {
		return err
	}
	_, err = r.tx.ExecContext(ctx, "INSERT INTO answers(case_id,question,claims,at) VALUES(?,?,?,?)", id, q, string(raw), nanos(at))
	return err
}
func (r explanationRepo) Answers(ctx context.Context, id int) ([]port.AnswerRow, error) {
	rows, err := r.tx.QueryContext(ctx, "SELECT question,claims,at FROM answers WHERE case_id=? ORDER BY at,id", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []port.AnswerRow
	for rows.Next() {
		var a port.AnswerRow
		var at int64
		var raw []byte
		if err := rows.Scan(&a.Question, &raw, &at); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(raw, &a.Claims); err != nil {
			return nil, err
		}
		a.At = fromNanos(at)
		out = append(out, a)
	}
	return out, rows.Err()
}
func (r explanationRepo) PutEntry(ctx context.Context, id ledger.EntryID, e casework.Explanation) error {
	raw, err := json.Marshal(e)
	if err != nil {
		return err
	}
	_, err = r.tx.ExecContext(ctx, "INSERT INTO entry_insights(entry,explanation) VALUES(?,?) ON CONFLICT(entry) DO UPDATE SET explanation=excluded.explanation", id, string(raw))
	return err
}
func (r explanationRepo) Entry(ctx context.Context, id ledger.EntryID) (casework.Explanation, error) {
	var raw []byte
	var e casework.Explanation
	err := r.tx.QueryRowContext(ctx, "SELECT explanation FROM entry_insights WHERE entry=?", id).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		err = errs.ErrNotFound
	}
	if err == nil {
		err = json.Unmarshal(raw, &e)
	}
	return e, err
}
