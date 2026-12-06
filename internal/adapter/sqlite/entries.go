package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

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
	atNanos := nanos(e.At)
	res, err := r.tx.ExecContext(ctx, insertEntry,
		string(e.ID), int64(e.Severity), atNanos, e.Node, string(e.Kind),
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
	if n == 1 {
		if tw, ok := r.tx.(*txn); ok {
			tw.recordDensity(atNanos, int64(e.Severity))
		}
		return true, nil
	}
	return false, nil
}

func (r entryRepo) Get(ctx context.Context, id ledger.EntryID) (ledger.Entry, error) {
	row := r.tx.QueryRowContext(ctx, `SELECT `+entryColumns+` FROM entries WHERE id = ?`, string(id))
	var sc entryScanner
	sc.init()
	e, err := sc.scan(row)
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
	page := ledger.Page{Entries: make([]ledger.Entry, 0, min(q.Limit+1, ledger.MaxLimit+1))}
	var sc entryScanner
	sc.init()
	for rows.Next() {
		e, err := sc.scan(rows)
		if err != nil {
			return ledger.Page{}, fmt.Errorf("list entries: %w", err)
		}
		page.Entries = append(page.Entries, e)
	}
	if err := rows.Err(); err != nil {
		return ledger.Page{}, fmt.Errorf("list entries: %w", err)
	}
	if len(page.Entries) == 0 {
		page.Entries = nil
	} else if len(page.Entries) > q.Limit {
		page.Entries = page.Entries[:q.Limit]
		next := page.Entries[q.Limit-1].Cursor()
		page.Next = &next
	}
	return page, nil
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
		if len(q.Kinds) == 1 {
			conds = append(conds, "kind = ?")
			args = append(args, string(q.Kinds[0]))
		} else {
			marks := strings.TrimSuffix(strings.Repeat("?, ", len(q.Kinds)), ", ")
			conds = append(conds, "kind IN ("+marks+")")
			for _, k := range q.Kinds {
				args = append(args, string(k))
			}
		}
		if !slices.Contains(q.Kinds, ledger.KindExec) && !slices.Contains(q.Kinds, ledger.KindExit) {
			conds = append(conds, "kind NOT IN ('exec', 'exit')")
		}
	}
	if q.MinSeverity > 0 {
		if q.MinSeverity >= ledger.SeverityHigh {
			conds = append(conds, "severity >= 3")
			if q.MinSeverity > ledger.SeverityHigh {
				conds = append(conds, "severity >= ?")
				args = append(args, int64(q.MinSeverity))
			}
		} else {
			conds = append(conds, "severity >= ?")
			args = append(args, int64(q.MinSeverity))
		}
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
	if q.Node != "" {
		conds = append(conds, "node <> ''", "node = ?")
		args = append(args, q.Node)
	}
	if q.AllowedNodes != nil {
		if len(q.AllowedNodes) == 0 {
			conds = append(conds, "1 = 0")
		} else {
			if !slices.Contains(q.AllowedNodes, "") {
				conds = append(conds, "node <> ''")
			}
			marks := strings.TrimSuffix(strings.Repeat("?, ", len(q.AllowedNodes)), ", ")
			conds = append(conds, "node IN ("+marks+")")
			for _, n := range q.AllowedNodes {
				args = append(args, n)
			}
		}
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

// entryScanner reuses scan destinations across rows in one query so each row
// does not escape 25 destination variables and a varargs slice to the heap.
type entryScanner struct {
	id, node, kind, execID, parent, binary, procArgs, container string
	hook, argsJSON, policy, tagsJSON, action, gapsJSON          string
	exitSignal, cwd                                             string
	severity, at, pid, uid, started                             int64
	inInitTree, resolvedFileOpen                                bool
	auid, status                                                sql.NullInt64
	dest                                                        [25]any
}

func (sc *entryScanner) init() {
	sc.dest = [25]any{
		&sc.id, &sc.severity, &sc.at, &sc.node, &sc.kind, &sc.execID, &sc.parent, &sc.pid, &sc.uid,
		&sc.binary, &sc.procArgs, &sc.container, &sc.inInitTree, &sc.started,
		&sc.hook, &sc.argsJSON, &sc.policy, &sc.tagsJSON, &sc.action, &sc.gapsJSON, &sc.exitSignal,
		&sc.cwd, &sc.auid, &sc.status, &sc.resolvedFileOpen,
	}
}

func (sc *entryScanner) scan(s scanner) (ledger.Entry, error) {
	if err := s.Scan(sc.dest[:]...); err != nil {
		return ledger.Entry{}, err
	}
	var err error
	e := ledger.Entry{
		ID:       ledger.EntryID(sc.id),
		Severity: ledger.Severity(sc.severity),
		At:       fromNanos(sc.at),
		Node:     sc.node,
		Kind:     ledger.Kind(sc.kind),
		Process: ledger.ProcessRef{
			ExecID:     ledger.ExecID(sc.execID),
			Parent:     ledger.ExecID(sc.parent),
			PID:        uint32(sc.pid),
			UID:        uint32(sc.uid),
			Binary:     sc.binary,
			Args:       sc.procArgs,
			Cwd:        sc.cwd,
			Container:  ledger.ContainerID(sc.container),
			InInitTree: sc.inInitTree,
			Started:    fromNanos(sc.started),
		},
		Hook:             sc.hook,
		Policy:           sc.policy,
		Action:           ledger.Action(sc.action),
		ExitSignal:       sc.exitSignal,
		ResolvedFileOpen: sc.resolvedFileOpen,
	}
	if e.Process.AUID, err = fromNullable(sc.auid); err != nil {
		return ledger.Entry{}, fmt.Errorf("proc_auid: %w", err)
	}
	if e.ExitStatus, err = fromNullable(sc.status); err != nil {
		return ledger.Entry{}, fmt.Errorf("exit_status: %w", err)
	}
	if e.Args, err = fromJSON[string](sc.argsJSON); err != nil {
		return ledger.Entry{}, err
	}
	if e.Tags, err = fromJSON[string](sc.tagsJSON); err != nil {
		return ledger.Entry{}, err
	}
	if e.Gaps, err = fromJSON[ledger.Gap](sc.gapsJSON); err != nil {
		return ledger.Entry{}, err
	}
	return e, nil
}
