package decide

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func evidence(ctx context.Context, r port.Repos, e ledger.Entry, p *program) (decision.Facts, error) {
	id := e.Process.Container
	c, err := readContainer(ctx, r.Containers(), id)
	if err != nil {
		return decision.Facts{}, err
	}
	q := ledger.Query{Container: id, From: e.At.Add(-p.evidence.Window), Until: e.At.Add(p.Graph.Settle() + time.Nanosecond), Limit: ledger.MaxLimit}
	page, err := r.Entries().List(ctx, q)
	if err != nil {
		return decision.Facts{}, err
	}
	var related map[ledger.ExecID]bool
	if p.evidence.Scope == decision.ScopeProcessTree {
		ps, err := sessionProcesses(ctx, r.Processes(), e, page.Entries)
		if err != nil {
			return decision.Facts{}, err
		}
		related = ledger.Related(ps, e.Process.ExecID)
	}
	f := decision.Facts{Entry: e, Container: c}
	for _, entry := range page.Entries {
		if entry.Node != e.Node || entry.Process.Container != id || related != nil && !related[entry.Process.ExecID] {
			continue
		}
		f.Entries = append(f.Entries, entry)
		if len(f.Entries) == p.evidence.MaxEntries {
			break
		}
	}
	slices.Reverse(f.Entries)
	return f, nil
}

// Only ancestors of the candidate entries can connect them to the entering
// process. Reading those records once avoids both a full-container scan
// and dropping an old session from a large container's newest processes.
func sessionProcesses(ctx context.Context, repo port.ProcessRepository, e ledger.Entry, entries []ledger.Entry) ([]ledger.Process, error) {
	seen := map[ledger.ExecID]bool{}
	ids := []ledger.ExecID{e.Process.ExecID}
	for _, row := range entries {
		if row.Node == e.Node && row.Process.Container == e.Process.Container {
			ids = append(ids, row.Process.ExecID)
		}
	}
	var ps []ledger.Process
	for _, id := range ids {
		for id != "" && !seen[id] {
			seen[id] = true
			p, err := repo.Get(ctx, id)
			if errors.Is(err, errs.ErrNotFound) {
				break
			}
			if err != nil {
				return nil, err
			}
			if p.Container != e.Process.Container {
				break
			}
			ps = append(ps, p)
			id = p.Parent
		}
	}
	return ps, nil
}

func readContainer(ctx context.Context, r port.ContainerRepository, id ledger.ContainerID) (ledger.Container, error) {
	c, err := r.Get(ctx, id)
	if errors.Is(err, errs.ErrNotFound) {
		return ledger.Container{ID: id}, nil
	}
	return c, err
}
