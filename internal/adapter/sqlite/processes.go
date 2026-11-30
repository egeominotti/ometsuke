package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

const processColumns = `exec_id, parent, pid, uid, binary, args, container_id, in_init_tree, started, exited,
exit_signal, cwd, auid, exit_status, replaced_by, exec_seen`

const upsertProcess = `INSERT INTO processes (` + processColumns + `)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(exec_id) DO UPDATE SET
	parent = excluded.parent, pid = excluded.pid, uid = excluded.uid,
	binary = excluded.binary, args = excluded.args, container_id = excluded.container_id,
	in_init_tree = excluded.in_init_tree, started = excluded.started, exited = excluded.exited,
	exit_signal = excluded.exit_signal, cwd = excluded.cwd, auid = excluded.auid,
	exit_status = excluded.exit_status, replaced_by = excluded.replaced_by, exec_seen = excluded.exec_seen`

// byContainer reads a container's newest processes in the order of the
// processes_container_started index, so it never sorts them all.
const byContainer = `SELECT ` + processColumns + ` FROM processes WHERE container_id = ? ORDER BY started DESC, exec_id DESC LIMIT ?`

const processFetchChunk = 250

type processRepo struct{ tx querier }

// Upsert merges observations in arrival order against the stored record.
// Existing rows are loaded in chunks so a batch touching many processes does
// not run one SELECT per process, and each distinct process is written once.
func (r processRepo) Upsert(ctx context.Context, ps []ledger.Process) error {
	if len(ps) == 0 {
		return nil
	}
	if len(ps) == 1 {
		p := ps[0]
		previous, err := r.Get(ctx, p.ExecID)
		if err != nil && !errors.Is(err, errs.ErrNotFound) {
			return err
		}
		if err == nil {
			p = previous.Merge(p)
		}
		return r.writeProcess(ctx, p)
	}
	last := make(map[ledger.ExecID]int, len(ps))
	unique := make([]ledger.ExecID, 0, len(ps))
	for i := range ps {
		id := ps[i].ExecID
		if _, seen := last[id]; !seen {
			unique = append(unique, id)
		}
		last[id] = i
	}
	pending, err := r.getBatch(ctx, unique)
	if err != nil {
		return err
	}
	for i, p := range ps {
		if previous, found := pending[p.ExecID]; found {
			p = previous.Merge(p)
		}
		if last[p.ExecID] != i {
			pending[p.ExecID] = p
			continue
		}
		delete(pending, p.ExecID)
		if err := r.writeProcess(ctx, p); err != nil {
			return err
		}
	}
	return nil
}

func (r processRepo) writeProcess(ctx context.Context, p ledger.Process) error {
	_, err := r.tx.ExecContext(ctx, upsertProcess,
		string(p.ExecID), string(p.Parent), int64(p.PID), int64(p.UID), p.Binary, p.Args,
		string(p.Container), p.InInitTree, nanos(p.Started), nanos(p.Exited), p.ExitSignal,
		p.Cwd, nullable(p.AUID), nullable(p.ExitStatus), string(p.ReplacedBy), p.ExecSeen)
	if err != nil {
		return fmt.Errorf("upsert process %q: %w", p.ExecID, err)
	}
	return nil
}

func (r processRepo) getBatch(ctx context.Context, ids []ledger.ExecID) (map[ledger.ExecID]ledger.Process, error) {
	found := make(map[ledger.ExecID]ledger.Process, len(ids))
	if len(ids) == 1 {
		p, err := r.Get(ctx, ids[0])
		if err != nil && !errors.Is(err, errs.ErrNotFound) {
			return nil, err
		}
		if err == nil {
			found[p.ExecID] = p
		}
		return found, nil
	}
	var sc processScanner
	sc.init()
	args := make([]any, 0, min(len(ids), processFetchChunk))
	for start := 0; start < len(ids); start += processFetchChunk {
		chunk := ids[start:min(start+processFetchChunk, len(ids))]
		args = args[:0]
		for _, id := range chunk {
			args = append(args, string(id))
		}
		query := `SELECT ` + processColumns + ` FROM processes WHERE exec_id IN (` + strings.Repeat("?,", len(chunk)-1) + `?)`
		rows, err := r.tx.QueryContext(ctx, query, args...)
		if err != nil {
			return nil, fmt.Errorf("get processes batch: %w", err)
		}
		for rows.Next() {
			p, err := sc.scan(rows)
			if err != nil {
				rows.Close()
				return nil, fmt.Errorf("get processes batch: %w", err)
			}
			found[p.ExecID] = p
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, fmt.Errorf("get processes batch: %w", err)
		}
		rows.Close()
	}
	return found, nil
}

func (r processRepo) Get(ctx context.Context, id ledger.ExecID) (ledger.Process, error) {
	row := r.tx.QueryRowContext(ctx, `SELECT `+processColumns+` FROM processes WHERE exec_id = ?`, string(id))
	var sc processScanner
	sc.init()
	p, err := sc.scan(row)
	if errors.Is(err, sql.ErrNoRows) {
		return ledger.Process{}, fmt.Errorf("process %q: %w", id, errs.ErrNotFound)
	}
	if err != nil {
		return ledger.Process{}, fmt.Errorf("get process %q: %w", id, err)
	}
	return p, nil
}

// ByContainer returns the container's limit most recently started processes,
// newest first. An unknown start is stored as 0, so it sorts as the oldest.
func (r processRepo) ByContainer(ctx context.Context, id ledger.ContainerID, limit int) ([]ledger.Process, error) {
	if limit <= 0 { // SQLite reads a negative LIMIT as no limit at all
		return nil, fmt.Errorf("processes limit %d: %w", limit, errs.ErrInvalid)
	}
	rows, err := r.tx.QueryContext(ctx, byContainer, string(id), limit)
	if err != nil {
		return nil, fmt.Errorf("processes of container %q: %w", id, err)
	}
	defer rows.Close()
	out := make([]ledger.Process, 0, min(limit, ledger.TreeLimit+1))
	var sc processScanner
	sc.init()
	for rows.Next() {
		p, err := sc.scan(rows)
		if err != nil {
			return nil, fmt.Errorf("processes of container %q: %w", id, err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("processes of container %q: %w", id, err)
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

// scanner is satisfied by *sql.Row and *sql.Rows.
type scanner interface{ Scan(dest ...any) error }

// processScanner reuses scan destinations across rows in one query.
type processScanner struct {
	execID, parent, binary, args, container, exitSignal, cwd, replacedBy string
	pid, uid, started, exited                                            int64
	inInitTree, execSeen                                                 bool
	auid, status                                                         sql.NullInt64
	dest                                                                 [16]any
}

func (sc *processScanner) init() {
	sc.dest = [16]any{
		&sc.execID, &sc.parent, &sc.pid, &sc.uid, &sc.binary, &sc.args, &sc.container,
		&sc.inInitTree, &sc.started, &sc.exited, &sc.exitSignal,
		&sc.cwd, &sc.auid, &sc.status, &sc.replacedBy, &sc.execSeen,
	}
}

func (sc *processScanner) scan(s scanner) (ledger.Process, error) {
	if err := s.Scan(sc.dest[:]...); err != nil {
		return ledger.Process{}, err
	}
	var err error
	p := ledger.Process{
		ExecID:     ledger.ExecID(sc.execID),
		Parent:     ledger.ExecID(sc.parent),
		PID:        uint32(sc.pid),
		UID:        uint32(sc.uid),
		Binary:     sc.binary,
		Args:       sc.args,
		Cwd:        sc.cwd,
		Container:  ledger.ContainerID(sc.container),
		InInitTree: sc.inInitTree,
		Started:    fromNanos(sc.started),
		Exited:     fromNanos(sc.exited),
		ExitSignal: sc.exitSignal,
		ReplacedBy: ledger.ExecID(sc.replacedBy),
		ExecSeen:   sc.execSeen,
	}
	if p.AUID, err = fromNullable(sc.auid); err != nil {
		return ledger.Process{}, fmt.Errorf("auid: %w", err)
	}
	if p.ExitStatus, err = fromNullable(sc.status); err != nil {
		return ledger.Process{}, fmt.Errorf("exit_status: %w", err)
	}
	return p, nil
}
