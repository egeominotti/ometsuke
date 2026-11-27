package alert

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/egress"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type EgressEvidence struct {
	Key, Generation, Address, Revision string
	Port                               uint16
	Count                              uint64
	Last                               time.Time
}

// FromEgress emits only the existing minimal notification externally. The identity,
// address, policy revision and running count are for local investigation.
func FromEgress(t egress.Target, a egress.Attempt, enabled bool, received time.Time) (Record, bool) {
	if a.Revision == "" || a.Count == 0 || a.At.IsZero() || (a.Verdict != "outside" && a.Verdict != "denied") {
		return Record{}, false
	}
	kind := ledger.SignalEgressOutside
	if a.Verdict == "denied" {
		kind = ledger.SignalEgressDenied
	}
	buf, _ := json.Marshal([]any{"egress", t.Key, t.Generation, a.Address, a.Port, a.Revision})
	h := sha256.Sum256(buf)
	r := Record{ID: hex.EncodeToString(h[:]), Kind: kind, ObservedAt: a.At, State: Disabled,
		Egress: &EgressEvidence{Key: t.Key, Generation: t.Generation, Address: a.Address, Port: a.Port, Revision: a.Revision, Count: a.Count, Last: a.At}}
	if enabled {
		r.State = Pending
		r.NextAttempt = received
	}
	return r, true
}

// MergeEgress updates an existing alert without queuing the notification again.
func (r Record) MergeEgress(fresh Record) Record {
	e := *r.Egress
	e.Count = egress.Sum(e.Count, fresh.Egress.Count)
	if fresh.Egress.Last.After(e.Last) {
		e.Last = fresh.Egress.Last
	}
	if fresh.ObservedAt.Before(r.ObservedAt) {
		r.ObservedAt = fresh.ObservedAt
	}
	if fresh.Kind == ledger.SignalEgressDenied {
		r.Kind = fresh.Kind
	}
	r.Egress = &e
	return r
}

// Latest orders active tuple alerts by their most recent observed attempt.
func (r Record) Latest() time.Time {
	if r.Egress != nil {
		return r.Egress.Last
	}
	return r.ObservedAt
}
