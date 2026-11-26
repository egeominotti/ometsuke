package porttest

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func alertOutbox(t *testing.T, u port.UnitOfWork) {
	ctx := t.Context()
	s := ledger.ThreatSignal{Kind: ledger.SignalTemporaryTCP, At: epoch, Entries: []ledger.EntryID{"start", "first"}}
	a := alert.FromSignal(s, true)
	do(t, u, func(ctx context.Context, r port.Repos) error { return r.Alerts().Add(ctx, a) })
	s.Entries = []ledger.EntryID{"start", "next"}
	again := alert.FromSignal(s, true)
	do(t, u, func(ctx context.Context, r port.Repos) error { return r.Alerts().Add(ctx, again) })
	do(t, u, func(ctx context.Context, r port.Repos) error {
		got, err := r.Alerts().Due(ctx, epoch)
		if err != nil {
			return err
		}
		if !slices.Equal(got.EvidenceIDs, []ledger.EntryID{"start", "first"}) {
			t.Fatalf("overwrote the original evidence: %+v", got)
		}
		got.Settle(false, epoch)
		return r.Alerts().Settle(ctx, got)
	})
	do(t, u, func(ctx context.Context, r port.Repos) error {
		if _, err := r.Alerts().Due(ctx, epoch); !errors.Is(err, errs.ErrNotFound) {
			t.Fatalf("retry due too soon: %v", err)
		}
		records, err := r.Alerts().Newest(ctx, 3)
		if err != nil {
			return err
		}
		if len(records) != 1 || records[0].Attempts != 1 {
			t.Fatalf("dedup or attempt persistence: %+v", records)
		}
		got, err := r.Alerts().Due(ctx, epoch.Add(time.Second))
		if err != nil || got.ID != a.ID {
			t.Fatalf("retry missing: %+v %v", got, err)
		}
		return r.Alerts().DisablePending(ctx)
	})
	if err := u.Read(ctx, func(r port.Repos) error {
		records, err := r.Alerts().Newest(ctx, 1)
		if err != nil {
			return err
		}
		if records[0].State != alert.Disabled {
			t.Fatal("queued delivery survived configuration change")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func alertPeer(t *testing.T, u port.UnitOfWork) {
	start := MakeEntry(t, Spec{Exec: "proc", Kind: ledger.KindExec, At: epoch, Binary: "/tmp/worker"})
	peer := func(delta int, binary string) ledger.Entry {
		return MakeEntry(t, Spec{Exec: "proc", Kind: ledger.KindKprobe, Hook: "tcp_connect", At: epoch.Add(time.Duration(delta) * time.Second), Binary: binary})
	}
	net := peer(2, "/tmp/worker")
	truncated := peer(3, "/tmp/worker")
	truncated.Gaps = []ledger.Gap{ledger.GapTruncated}
	do(t, u, func(ctx context.Context, r port.Repos) error {
		return AddEntries(ctx, r.Entries(), start, net, truncated, peer(4, "/tmp/other"), peer(-1, "/tmp/worker"))
	})
	do(t, u, func(ctx context.Context, r port.Repos) error {
		found, err := r.Alerts().Peer(ctx, start)
		if err != nil || found.ID != net.ID {
			t.Fatalf("eligible later connection = %s, %v", found.ID, err)
		}
		found, err = r.Alerts().Peer(ctx, net)
		if err != nil || found.ID != start.ID {
			t.Fatalf("earlier start = %s, %v", found.ID, err)
		}
		return nil
	})
}
