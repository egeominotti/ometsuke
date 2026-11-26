package alerts

import (
	"context"
	"errors"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// Observe runs in the transaction that stored fresh. Only candidates query
// prior evidence, including earlier batches and ledger rows from older builds.
func Observe(ctx context.Context, r port.Repos, fresh []ledger.Entry, receivedAt time.Time) error {
	var enabled *bool
	for _, e := range fresh {
		kind := ledger.SignalCandidate(e)
		if kind == "" {
			continue
		}
		signals, err := observedSignals(ctx, r.Alerts(), e, kind)
		if err != nil {
			return err
		}
		for _, signal := range signals {
			if enabled == nil {
				value, err := setting(ctx, r, enabledKey)
				if err != nil {
					return err
				}
				enabled = new(value == "true")
			}
			record := alert.FromSignal(signal, *enabled)
			if record.State == alert.Pending {
				// Queue in arrival time even when replayed evidence is historical.
				record.NextAttempt = receivedAt
			}
			if err := r.Alerts().Add(ctx, record); err != nil {
				return err
			}
		}
	}
	return nil
}

// A start and a later connection are independently reviewable. Preserve the
// start whether its matching peer arrived first, last, or in this batch.
func observedSignals(ctx context.Context, r port.AlertRepository, e ledger.Entry, kind ledger.SignalKind) ([]ledger.ThreatSignal, error) {
	single := ledger.ThreatSignals([]ledger.Entry{e})
	if kind == ledger.SignalCredentialOpen {
		return single, nil
	}
	peer, err := r.Peer(ctx, e)
	if errors.Is(err, errs.ErrNotFound) {
		return single, nil
	}
	if err != nil {
		return nil, err
	}
	return append(single, ledger.ThreatSignals([]ledger.Entry{e, peer})...), nil
}
