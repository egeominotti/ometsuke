package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"iter"
	"time"
)

type caseRepo repos

const caseFields = "graph,revision,opened_at,entry,process,pid,container,container_name,node,propose,route,evidence,also_count,state,seal,sealed_at,reason_draft"

func caseValues(c casework.Case) ([]any, error) {
	route, err := json.Marshal(c.Route)
	if err != nil {
		return nil, err
	}
	if c.Evidence == nil {
		c.Evidence = []ledger.EntryID{}
	}
	evidence, err := json.Marshal(c.Evidence)
	if err != nil {
		return nil, err
	}
	seal, err := json.Marshal(c.Seal)
	if err != nil {
		return nil, err
	}
	var sealed int64
	if c.Seal != nil {
		sealed = nanos(c.Seal.At)
	}
	return []any{c.Graph, c.Revision, nanos(c.OpenedAt), c.Entry, c.Process, c.PID, c.Container, c.ContainerName, c.Node, c.Propose, string(route), string(evidence), c.Also, c.State, string(seal), sealed, c.ReasonDraft}, nil
}
func (r caseRepo) Add(ctx context.Context, c casework.Case) (int, error) {
	vals, err := caseValues(c)
	if err != nil {
		return 0, err
	}
	res, err := r.tx.ExecContext(ctx, `INSERT INTO cases(`+caseFields+`) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT(graph,propose,container) WHERE state='waiting' DO NOTHING`, vals...)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	if n == 0 {
		return 0, errs.ErrConflict
	}
	id, err := res.LastInsertId()
	return int(id), err
}
func (r caseRepo) Put(ctx context.Context, c casework.Case) error {
	vals, err := caseValues(c)
	if err != nil {
		return err
	}
	res, err := r.tx.ExecContext(ctx, `UPDATE cases SET (`+caseFields+`)=(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?) WHERE id=?`, append(vals, c.ID)...)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return errs.ErrNotFound
	}
	return err
}

const selectCases = "SELECT id," + caseFields + " FROM cases "

func readCase(row interface{ Scan(...any) error }) (casework.Case, error) {
	var c casework.Case
	var route, seal, evidence string
	var opened, sealed int64
	err := row.Scan(&c.ID, &c.Graph, &c.Revision, &opened, &c.Entry, &c.Process, &c.PID, &c.Container, &c.ContainerName, &c.Node, &c.Propose, &route, &evidence, &c.Also, &c.State, &seal, &sealed, &c.ReasonDraft)
	if errors.Is(err, sql.ErrNoRows) {
		return c, errs.ErrNotFound
	}
	if err != nil {
		return c, err
	}
	c.OpenedAt = fromNanos(opened)
	if err = json.Unmarshal([]byte(route), &c.Route); err != nil {
		return c, err
	}
	if err = json.Unmarshal([]byte(evidence), &c.Evidence); err != nil {
		return c, err
	}
	err = json.Unmarshal([]byte(seal), &c.Seal)
	return c, err
}
func (r caseRepo) Get(ctx context.Context, id int) (casework.Case, error) {
	return readCase(r.tx.QueryRowContext(ctx, selectCases+"WHERE id=?", id))
}
func (r caseRepo) WaitingFor(ctx context.Context, g, p string, id ledger.ContainerID) (casework.Case, error) {
	return readCase(r.tx.QueryRowContext(ctx, selectCases+"WHERE state='waiting' AND graph=? AND propose=? AND container=?", g, p, id))
}
func (r caseRepo) WithEvidence(ctx context.Context, entry ledger.EntryID) (casework.Case, error) {
	return readCase(r.tx.QueryRowContext(ctx, selectCases+"WHERE id IN (SELECT case_id FROM case_entries WHERE entry=?) ORDER BY opened_at DESC,id DESC LIMIT 1", entry))
}

const newestIDWithProcessEvidence = `SELECT c.id FROM entries AS e
	JOIN case_entries AS ce ON ce.entry=e.id
	JOIN cases AS c ON c.id=ce.case_id
	WHERE e.proc_exec_id=? ORDER BY c.opened_at DESC,c.id DESC LIMIT 1`

func (r caseRepo) NewestIDWithProcessEvidence(ctx context.Context, process ledger.ExecID) (int, error) {
	var id int
	err := r.tx.QueryRowContext(ctx, newestIDWithProcessEvidence, process).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, errs.ErrNotFound
	}
	return id, err
}
func (r caseRepo) WaitingCount(ctx context.Context) (int, error) {
	var count int
	err := r.tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM cases WHERE state='waiting'").Scan(&count)
	return count, err
}
func (r caseRepo) Waiting(ctx context.Context, limit int) ([]casework.Case, error) {
	const query = "WHERE state='waiting' ORDER BY opened_at DESC,id DESC"
	if limit > 0 {
		return r.list(ctx, query+" LIMIT ?", limit)
	}
	return r.list(ctx, query)
}
func (r caseRepo) Sealed(ctx context.Context, since time.Time) ([]casework.Case, error) {
	return r.list(ctx, "WHERE state='sealed' AND sealed_at>=? ORDER BY sealed_at DESC,id DESC", nanos(since))
}
func (r caseRepo) list(ctx context.Context, q string, args ...any) ([]casework.Case, error) {
	rows, err := r.tx.QueryContext(ctx, selectCases+q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cs []casework.Case
	for rows.Next() {
		c, err := readCase(rows)
		if err != nil {
			return nil, err
		}
		cs = append(cs, c)
	}
	return cs, rows.Err()
}

func (r caseRepo) GraphRoutes(ctx context.Context, graph string, revision int) iter.Seq2[port.CaseRoute, error] {
	return func(yield func(port.CaseRoute, error) bool) {
		rows, err := r.tx.QueryContext(ctx, "SELECT id,propose,route FROM cases WHERE graph=? AND revision=? ORDER BY opened_at DESC,id DESC", graph, revision)
		if err != nil {
			yield(port.CaseRoute{}, err)
			return
		}
		defer rows.Close()
		for rows.Next() {
			var c port.CaseRoute
			var route string
			err := rows.Scan(&c.ID, &c.Propose, &route)
			if err == nil {
				err = json.Unmarshal([]byte(route), &c.Route)
			}
			if !yield(c, err) || err != nil {
				return
			}
		}
		if err := rows.Err(); err != nil {
			yield(port.CaseRoute{}, err)
		}
	}
}
