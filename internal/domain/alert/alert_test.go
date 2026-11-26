package alert_test

import (
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"testing"
	"time"
)

func TestCorrelatedNotificationsDeduplicateSubsequentConnections(t *testing.T) {
	signal := ledger.ThreatSignal{Kind: ledger.SignalTemporaryTCP, Entries: []ledger.EntryID{"start", "first"}}
	first := alert.FromSignal(signal, true)
	signal.Entries = []ledger.EntryID{"start", "next"}
	second := alert.FromSignal(signal, true)
	if first.ID != second.ID {
		t.Fatal("same process triggers another network alert")
	}
	signal.Entries = []ledger.EntryID{"another", "different"}
	if alert.FromSignal(signal, true).ID == first.ID {
		t.Fatal("distinct starts merged")
	}
	signal.Kind = ledger.SignalTemporaryExec
	signal.Entries = []ledger.EntryID{"start"}
	if alert.FromSignal(signal, true).ID == first.ID {
		t.Fatal("standalone and correlated alerts merged")
	}
}
func TestDestinationHostDisclosesOnlyHostname(t *testing.T) {
	got, err := alert.DestinationHost("http://127.0.0.1:43123/private?api_key=secret")
	if got != "127.0.0.1" || err != nil {
		t.Fatalf("got %q, %v", got, err)
	}
}
func TestRetriesHaveBoundedBackoffAndStopAfterFifthFailure(t *testing.T) {
	now := time.Now()
	r := alert.Record{State: alert.Pending}
	for i, delay := range []time.Duration{1, 2, 4, 8} {
		r.Settle(false, now)
		if r.State != alert.Pending || r.Attempts != i+1 || r.NextAttempt.Sub(now) != delay*time.Second {
			t.Fatalf("attempt %d = %+v", i+1, r)
		}
	}
	r.Settle(false, now)
	if r.State != alert.Failed || r.Attempts != 5 || !r.NextAttempt.IsZero() {
		t.Fatalf("final = %+v", r)
	}
}
