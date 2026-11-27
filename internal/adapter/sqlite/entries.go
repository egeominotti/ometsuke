package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

const entryColumns = `id, severity, at, node, kind, proc_exec_id, proc_parent, proc_pid, proc_uid,
proc_binary, proc_args, container_id, proc_in_init_tree, proc_started, hook, args, policy, tags,
action, gaps, exit_signal, proc_cwd, proc_auid, exit_status, resolved_file_open`

const insertEntry = `INSERT OR IGNORE INTO entries (` + entryColumns + `)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

type entryRepo struct{ tx querier }

// Add inserts e, ignoring it when its ID is already stored; the affected row
// count tells which happened. e.ParentProcess and e.ReplacesParent are not
// stored: ingest turns them into process records.
func (r entryRepo) Add(ctx context.Context, e ledger.Entry) (bool, error) {
	args, err := toJSON(e.Args)
	if err != nil {
		return false, err
	}
	tags, err := toJSON(e.Tags)
	if err != nil {
		return false, err
	}
	gaps, err := toJSON(e.Gaps)
	if err != nil {
		return false, err
	}
	p := e.Process
	res, err := r.tx.ExecContext(ctx, insertEntry,
		string(e.ID), int64(e.Severity), nanos(e.At), e.Node, string(e.Kind),
		string(p.ExecID), string(p.Parent), int64(p.PID), int64(p.UID), p.Binary, p.Args,
		string(p.Container), p.InInitTree, nanos(p.Started),
		e.Hook, args, e.Policy, tags, string(e.Action), gaps, e.ExitSignal,
		p.Cwd, nullable(p.AUID), nullable(e.ExitStatus), e.ResolvedFileOpen)
	if err != nil {
		return false, fmt.Errorf("add entry %q: %w", e.ID, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("add entry %q: %w", e.ID, err)
	}
	return n == 1, nil
}

func (r entryRepo) Get(ctx context.Context, id ledger.EntryID) (ledger.Entry, error) {
	row := r.tx.QueryRowContext(ctx, `SELECT `+entryColumns+` FROM entries WHERE id = ?`, string(id))
	e, err := scanEntry(row)
	if errors.Is(err, sql.ErrNoRows) {
		return ledger.Entry{}, fmt.Errorf("entry %q: %w", id, errs.ErrNotFound)
	}
	if err != nil {
		return ledger.Entry{}, fmt.Errorf("get entry %q: %w", id, err)
	}
	return e, nil
}

// List expects a normalized query. It reads one row beyond the limit to know
// whether another page follows.
func (r entryRepo) List(ctx context.Context, q ledger.Query) (ledger.Page, error) {
	if q.Limit <= 0 {
		return ledger.Page{}, fmt.Errorf("list limit %d: %w", q.Limit, errs.ErrInvalid)
	}
	where, args := listFilter(q)
	rows, err := r.tx.QueryContext(ctx,
		`SELECT `+entryColumns+` FROM entries`+where+` ORDER BY at DESC, id DESC LIMIT ?`,
		append(args, q.Limit+1)...)
	if err != nil {
		return ledger.Page{}, fmt.Errorf("list entries: %w", err)
	}
	defer rows.Close()
	var page ledger.Page
	for rows.Next() {
		e, err := scanEntry(rows)
		if err != nil {
			return ledger.Page{}, fmt.Errorf("list entries: %w", err)
		}
		page.Entries = append(page.Entries, e)
	}
	if err := rows.Err(); err != nil {
		return ledger.Page{}, fmt.Errorf("list entries: %w", err)
	}
	if len(page.Entries) > q.Limit {
		page.Entries = page.Entries[:q.Limit]
		next := page.Entries[q.Limit-1].Cursor()
		page.Next = &next
	}
	return page, nil
}

// Density counts the entries of the window in one grouped query: the bucket of
// a row is its offset from w.From divided by the step, both in nanoseconds.
func (r entryRepo) Density(ctx context.Context, w ledger.DensityWindow) (ledger.Density, error) {
	if w.Step <= 0 || w.Buckets <= 0 {
		return ledger.Density{}, fmt.Errorf("density window %+v: %w", w, errs.ErrInvalid)
	}
	from := nanos(w.From)
	rows, err := r.tx.QueryContext(ctx,
		`SELECT (at - ?) / ?, severity, COUNT(*) FROM entries WHERE at >= ? AND at < ? GROUP BY 1, 2`,
		from, int64(w.Step), from, nanos(w.Until))
	if err != nil {
		return ledger.Density{}, fmt.Errorf("density: %w", err)
	}
	defer rows.Close()
	d := ledger.NewDensity(w)
	for rows.Next() {
		var bucket, severity int64
		var n int
		if err := rows.Scan(&bucket, &severity, &n); err != nil {
			return ledger.Density{}, fmt.Errorf("density: %w", err)
		}
		d.Add(w.From.Add(time.Duration(bucket)*w.Step), ledger.Severity(severity), n)
	}
	if err := rows.Err(); err != nil {
		return ledger.Density{}, fmt.Errorf("density: %w", err)
	}
	return d, nil
}

// listFilter turns the query's filters into a WHERE clause and its arguments.
func listFilter(q ledger.Query) (string, []any) {
	var conds []string
	var args []any
	if !q.From.IsZero() {
		conds = append(conds, "at >= ?")
		args = append(args, nanos(q.From))
	}
	if !q.Until.IsZero() {
		conds = append(conds, "at < ?")
		args = append(args, nanos(q.Until))
	}
	if len(q.Kinds) > 0 {
		marks := strings.TrimSuffix(strings.Repeat("?, ", len(q.Kinds)), ", ")
		conds = append(conds, "kind IN ("+marks+")")
		for _, k := range q.Kinds {
			args = append(args, string(k))
		}
	}
	if q.MinSeverity > 0 {
		conds = append(conds, "severity >= ?")
		args = append(args, int64(q.MinSeverity))
	}
	if q.Container != "" {
		conds = append(conds, "container_id = ?")
		args = append(args, string(q.Container))
	}
	if q.Process != "" {
		conds = append(conds, "proc_exec_id = ?")
		args = append(args, string(q.Process))
	}
	if q.Policy != "" {
		conds = append(conds, "policy = ?")
		args = append(args, q.Policy)
	}
	if q.Before != nil {
		// The row comparison lets SQLite seek straight to the cursor in entries_at_id.
		conds = append(conds, "(at, id) < (?, ?)")
		args = append(args, nanos(q.Before.At), string(q.Before.ID))
	}
	if len(conds) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

func scanEntry(s scanner) (ledger.Entry, error) {
	var (
		e                                           ledger.Entry
		id, kind, execID, parent, container, action string
		severity, at, pid, uid, started             int64
		argsJSON, tagsJSON, gapsJSON                string
		auid, status                                sql.NullInt64
	)
	err := s.Scan(&id, &severity, &at, &e.Node, &kind, &execID, &parent, &pid, &uid,
		&e.Process.Binary, &e.Process.Args, &container, &e.Process.InInitTree, &started,
		&e.Hook, &argsJSON, &e.Policy, &tagsJSON, &action, &gapsJSON, &e.ExitSignal,
		&e.Process.Cwd, &auid, &status, &e.ResolvedFileOpen)
	if err != nil {
		return ledger.Entry{}, err
	}
	e.ID, e.Severity, e.At, e.Kind = ledger.EntryID(id), ledger.Severity(severity), fromNanos(at), ledger.Kind(kind)
	e.Process.ExecID, e.Process.Parent, e.Process.Container = ledger.ExecID(execID), ledger.ExecID(parent), ledger.ContainerID(container)
	e.Process.PID, e.Process.UID, e.Process.Started = uint32(pid), uint32(uid), fromNanos(started)
	if e.Process.AUID, err = fromNullable(auid); err != nil {
		return ledger.Entry{}, fmt.Errorf("proc_auid: %w", err)
	}
	if e.ExitStatus, err = fromNullable(status); err != nil {
		return ledger.Entry{}, fmt.Errorf("exit_status: %w", err)
	}
	e.Action = ledger.Action(action)
	if e.Args, err = fromJSON[string](argsJSON); err != nil {
		return ledger.Entry{}, err
	}
	if e.Tags, err = fromJSON[string](tagsJSON); err != nil {
		return ledger.Entry{}, err
	}
	if e.Gaps, err = fromJSON[ledger.Gap](gapsJSON); err != nil {
		return ledger.Entry{}, err
	}
	return e, nil
}
