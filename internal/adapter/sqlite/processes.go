package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

const processColumns = `exec_id, parent, pid, uid, binary, args, container_id, in_init_tree, started, exited,
exit_signal, cwd, auid, exit_status, replaced_by, exec_seen`

const upsertProcess = `INSERT OR REPLACE INTO processes (` + processColumns + `)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

// byContainer reads a container's newest processes in the order of the
// processes_container_started index, so it never sorts them all.
const byContainer = `SELECT ` + processColumns + ` FROM processes WHERE container_id = ? ORDER BY started DESC, exec_id DESC LIMIT ?`

type processRepo struct{ tx querier }

// Upsert merges observations in arrival order against the stored record.
// A burst touching one process needs one lookup and one write.
func (r processRepo) Upsert(ctx context.Context, ps []ledger.Process) error {
	last := make(map[ledger.ExecID]int)
	for i := range ps {
		last[ps[i].ExecID] = i
	}
	pending := make(map[ledger.ExecID]ledger.Process)
	for i, p := range ps {
		previous, found := pending[p.ExecID]
		if !found {
			var err error
			previous, err = r.Get(ctx, p.ExecID)
			if err != nil && !errors.Is(err, errs.ErrNotFound) {
				return err
			}
			found = err == nil
		}
		if found {
			p = previous.Merge(p)
		}
		if last[p.ExecID] != i {
			pending[p.ExecID] = p
			continue
		}
		delete(pending, p.ExecID)
		_, err := r.tx.ExecContext(ctx, upsertProcess,
			string(p.ExecID), string(p.Parent), int64(p.PID), int64(p.UID), p.Binary, p.Args,
			string(p.Container), p.InInitTree, nanos(p.Started), nanos(p.Exited), p.ExitSignal,
			p.Cwd, nullable(p.AUID), nullable(p.ExitStatus), string(p.ReplacedBy), p.ExecSeen)
		if err != nil {
			return fmt.Errorf("upsert process %q: %w", p.ExecID, err)
		}
	}
	return nil
}

func (r processRepo) Get(ctx context.Context, id ledger.ExecID) (ledger.Process, error) {
	row := r.tx.QueryRowContext(ctx, `SELECT `+processColumns+` FROM processes WHERE exec_id = ?`, string(id))
	p, err := scanProcess(row)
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
	var out []ledger.Process
	for rows.Next() {
		p, err := scanProcess(rows)
		if err != nil {
			return nil, fmt.Errorf("processes of container %q: %w", id, err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("processes of container %q: %w", id, err)
	}
	return out, nil
}

// scanner is satisfied by *sql.Row and *sql.Rows.
type scanner interface{ Scan(dest ...any) error }

func scanProcess(s scanner) (ledger.Process, error) {
	var (
		p                                     ledger.Process
		execID, parent, container, replacedBy string
		pid, uid, started, exited             int64
		auid, status                          sql.NullInt64
	)
	err := s.Scan(&execID, &parent, &pid, &uid, &p.Binary, &p.Args, &container,
		&p.InInitTree, &started, &exited, &p.ExitSignal,
		&p.Cwd, &auid, &status, &replacedBy, &p.ExecSeen)
	if err != nil {
		return ledger.Process{}, err
	}
	p.ExecID, p.Parent, p.Container = ledger.ExecID(execID), ledger.ExecID(parent), ledger.ContainerID(container)
	p.PID, p.UID = uint32(pid), uint32(uid)
	p.Started, p.Exited = fromNanos(started), fromNanos(exited)
	p.ReplacedBy = ledger.ExecID(replacedBy)
	if p.AUID, err = fromNullable(auid); err != nil {
		return ledger.Process{}, fmt.Errorf("auid: %w", err)
	}
	if p.ExitStatus, err = fromNullable(status); err != nil {
		return ledger.Process{}, fmt.Errorf("exit_status: %w", err)
	}
	return p, nil
}
