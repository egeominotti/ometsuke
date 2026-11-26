package policies

import (
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/defense"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// Autonomous observations are taken only from this process's committed live
// stream. Neither historical SQLite records nor a replay enter this buffer.
type AutonomyFeed struct {
	active atomic.Pointer[observationWindow]
}
type observationWindow struct {
	next            int
	managed         map[string]bool
	scope, observer string
	after           time.Time
	mu              sync.Mutex
	entries         []ledger.Entry
}

const observationLimit = 256

func (f *AutonomyFeed) start(scope, observer string, after time.Time) {
	f.active.Store(&observationWindow{managed: make(map[string]bool, targetLimit), scope: scope, observer: observer, after: after, entries: make([]ledger.Entry, 0, observationLimit)})
}
func (f *AutonomyFeed) stop() { f.active.Store(nil) }
func (f *AutonomyFeed) Publish(e ledger.Entry) {
	w := f.active.Load()
	if w == nil || !e.At.After(w.after) || (e.Kind != ledger.KindExec && (e.Kind != ledger.KindKprobe || e.Hook != "tcp_connect" || e.Policy != w.observer)) {
		return
	}
	_, target := ledger.WatchTarget(e)
	if !defense.InScope(w.scope, target) || slices.Contains(e.Gaps, ledger.GapFromProcfs) {
		return
	}
	// Exclude arguments, network addresses and other unrelated event fields.
	e = ledger.Entry{ID: e.ID, At: e.At, Node: e.Node, Kind: e.Kind, Process: ledger.ProcessRef{ExecID: e.Process.ExecID, Binary: target}, Hook: e.Hook, Policy: e.Policy}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.managed[target] {
		return
	}
	if len(w.entries) == observationLimit {
		w.entries[w.next] = e
		w.next = (w.next + 1) % observationLimit
		return
	}
	w.entries = append(w.entries, e)
}
func (f *AutonomyFeed) managed(target string, active bool) {
	if w := f.active.Load(); w != nil {
		w.mu.Lock()
		defer w.mu.Unlock()
		if active {
			w.managed[target] = true
		} else {
			delete(w.managed, target)
		}
	}
}
func (f *AutonomyFeed) signals(scope, observer string, now time.Time) []ledger.ThreatSignal {
	w := f.active.Load()
	if w == nil || w.scope != scope || w.observer != observer {
		return nil
	}
	w.mu.Lock()
	entries := slices.Clone(w.entries)
	w.mu.Unlock()
	since := now.Add(-candidateLifetime)
	entries = slices.DeleteFunc(entries, func(e ledger.Entry) bool { return e.At.Before(since) || e.At.After(now) })
	return ledger.ThreatSignals(entries)
}
