package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

type policyRepo struct{ tx querier }

const copyColumns = "name,text,hash,description,hooks,actions,lines,added_at,checked_at,loaded_at,problems,enforce_by,enforce_at,enforce_reason,enforce_source,reset_at,reset_seal_at,load_binding"

func optionalStamp(at time.Time) sql.NullInt64 {
	return sql.NullInt64{Int64: at.UnixNano(), Valid: !at.IsZero()}
}
func timeOfStamp(at sql.NullInt64) time.Time {
	if !at.Valid {
		return time.Time{}
	}
	return time.Unix(0, at.Int64).UTC()
}

func (r policyRepo) Put(ctx context.Context, c policy.Copy) error {
	hooks, err := json.Marshal(c.Spec.Hooks)
	if err != nil {
		return err
	}
	actions, err := json.Marshal(c.Spec.Actions)
	if err != nil {
		return err
	}
	problems, err := json.Marshal(c.Problems)
	if err != nil {
		return err
	}
	binding, err := json.Marshal(c.Binding)
	if err != nil {
		return err
	}
	var by, reason, source any
	var at sql.NullInt64
	if s := c.Enforce; s != nil {
		by, reason, source = s.By.Name, s.Reason, string(s.Source)
		at = optionalStamp(s.At)
	}
	_, err = r.tx.ExecContext(ctx, `INSERT INTO policy_copies (`+copyColumns+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
	ON CONFLICT(name) DO UPDATE SET text=excluded.text, hash=excluded.hash,description=excluded.description,
	hooks=excluded.hooks,actions=excluded.actions,lines=excluded.lines,added_at=excluded.added_at,
	checked_at=excluded.checked_at,loaded_at=excluded.loaded_at,problems=excluded.problems,enforce_by=excluded.enforce_by,
	enforce_at=excluded.enforce_at,enforce_reason=excluded.enforce_reason,enforce_source=excluded.enforce_source,
	reset_at=excluded.reset_at,reset_seal_at=excluded.reset_seal_at,load_binding=excluded.load_binding`,
		c.Spec.Name, c.Spec.Text, c.Hash, c.Spec.Description, string(hooks), string(actions), c.Spec.Lines, optionalStamp(c.AddedAt),
		optionalStamp(c.CheckedAt), optionalStamp(c.LoadedAt), string(problems), by, at, reason, source, optionalStamp(c.ResetAt), optionalStamp(c.ResetSealAt), string(binding))
	if err != nil {
		return fmt.Errorf("keep policy copy: %w", err)
	}
	return nil
}

func (r policyRepo) Get(ctx context.Context, name string) (policy.Copy, error) {
	c, err := scanCopy(r.tx.QueryRowContext(ctx, "SELECT "+copyColumns+" FROM policy_copies WHERE name=?", name))
	if errors.Is(err, sql.ErrNoRows) {
		return policy.Copy{}, errs.ErrNotFound
	}
	return c, err
}

func (r policyRepo) List(ctx context.Context) ([]policy.Copy, error) {
	rows, err := r.tx.QueryContext(ctx, "SELECT "+copyColumns+" FROM policy_copies ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []policy.Copy
	for rows.Next() {
		c, err := scanCopy(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func scanCopy(row interface{ Scan(...any) error }) (policy.Copy, error) {
	var c policy.Copy
	var hooks, actions, problems, binding []byte
	var added, checked, loaded, enforce, reset, resetSeal sql.NullInt64
	var by, reason, source sql.NullString
	if err := row.Scan(&c.Spec.Name, &c.Spec.Text, &c.Hash, &c.Spec.Description, &hooks, &actions, &c.Spec.Lines, &added, &checked, &loaded, &problems, &by, &enforce, &reason, &source, &reset, &resetSeal, &binding); err != nil {
		return policy.Copy{}, err
	}
	for _, field := range []struct {
		blob   []byte
		target any
	}{{hooks, &c.Spec.Hooks}, {actions, &c.Spec.Actions}, {problems, &c.Problems}, {binding, &c.Binding}} {
		if err := json.Unmarshal(field.blob, field.target); err != nil {
			return policy.Copy{}, fmt.Errorf("read policy copy: %w", err)
		}
	}
	c.AddedAt, c.CheckedAt, c.LoadedAt, c.ResetAt = timeOfStamp(added), timeOfStamp(checked), timeOfStamp(loaded), timeOfStamp(reset)
	c.ResetSealAt = timeOfStamp(resetSeal)
	if enforce.Valid {
		c.Enforce = &audit.Seal{By: audit.Operator(by.String), At: timeOfStamp(enforce), Reason: reason.String, Source: audit.ReasonSource(source.String), Verdict: audit.Approved}
	}
	return c, nil
}
