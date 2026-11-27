package porttest

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type alertRepo repos

func (r alertRepo) Peer(_ context.Context, e ledger.Entry) (ledger.Entry, error) {
	var best ledger.Entry
	kind := ledger.SignalCandidate(e)
	for _, p := range r.d.entries {
		if p.Node != e.Node || p.Process.ExecID != e.Process.ExecID || p.Process.Binary != e.Process.Binary {
			continue
		}
		switch kind {
		case ledger.SignalTemporaryTCP:
			if ledger.SignalCandidate(p) != ledger.SignalTemporaryExec || !p.At.Before(e.At) {
				continue
			}
		case ledger.SignalTemporaryExec:
			if ledger.SignalCandidate(p) != ledger.SignalTemporaryTCP || !p.At.After(e.At) {
				continue
			}
		default:
			return best, errs.ErrNotFound
		}
		if best.ID == "" || newestFirst(p, best) < 0 {
			best = p
		}
	}
	if best.ID == "" {
		return best, errs.ErrNotFound
	}
	return best, nil
}
func (r alertRepo) Add(_ context.Context, a alert.Record) error {
	if r.readOnly {
		return errReadOnly
	}
	if old, ok := r.d.alerts[a.ID]; ok && old.Egress != nil && a.Egress != nil {
		r.d.alerts[a.ID] = old.MergeEgress(a)
	} else if !ok {
		if a.Egress != nil {
			a.Egress = new(*a.Egress)
		}
		a.EvidenceIDs = slices.Clone(a.EvidenceIDs)
		a.Deliveries = slices.Clone(a.Deliveries)
		r.d.alerts[a.ID] = a
	}
	return nil
}
func (r alertRepo) Newest(_ context.Context, limit int) ([]alert.Record, error) {
	if limit < 1 {
		return nil, errs.ErrInvalid
	}
	var records []alert.Record
	for _, a := range r.d.alerts {
		if a.Egress != nil {
			a.Egress = new(*a.Egress)
		}
		a.EvidenceIDs = slices.Clone(a.EvidenceIDs)
		a.CompleteReceipts()
		records = append(records, a)
	}
	slices.SortFunc(records, func(a, b alert.Record) int {
		return cmp.Or(b.Latest().Compare(a.Latest()), cmp.Compare(b.ID, a.ID))
	})
	return records[:min(limit, len(records))], nil
}
func (r alertRepo) Due(_ context.Context, at time.Time) (alert.Record, error) {
	var first alert.Record
	for _, a := range r.d.alerts {
		if a.State != alert.Pending || a.NextAttempt.After(at) {
			continue
		}
		if first.ID == "" || cmp.Or(a.NextAttempt.Compare(first.NextAttempt), a.ObservedAt.Compare(first.ObservedAt), cmp.Compare(a.ID, first.ID)) < 0 {
			first = a
		}
	}
	if first.ID == "" {
		return first, errs.ErrNotFound
	}
	if first.Egress != nil {
		first.Egress = new(*first.Egress)
	}
	first.Deliveries = slices.Clone(first.Deliveries)
	first.EvidenceIDs = slices.Clone(first.EvidenceIDs)
	return first, nil
}
func (r alertRepo) Settle(_ context.Context, a alert.Record) error {
	if r.readOnly {
		return errReadOnly
	}
	old, ok := r.d.alerts[a.ID]
	if !ok || old.State != alert.Pending {
		return errs.ErrConflict
	}
	old.State, old.Attempts, old.NextAttempt = a.State, a.Attempts, a.NextAttempt
	r.d.alerts[a.ID] = old
	return nil
}
func (r alertRepo) DisablePending(_ context.Context) error {
	if r.readOnly {
		return errReadOnly
	}
	for id, a := range r.d.alerts {
		if a.State == alert.Pending {
			a.State = alert.Disabled
			a.NextAttempt = time.Time{}
			r.d.alerts[id] = a
		}
	}
	return nil
}
