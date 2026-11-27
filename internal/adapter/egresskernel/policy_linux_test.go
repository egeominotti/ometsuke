package egresskernel

import (
	"net/netip"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/egress"
)

func TestTrialDeadlineSelectsPreviouslyApprovedRevision(t *testing.T) {
	p := image{
		key{}:        {Mode: trial, Deadline: 120, Revision: label("new")},
		key{Lane: 1}: {Mode: enforce, Revision: label("previous")},
	}
	for _, tc := range []struct {
		at       uint64
		mode     uint32
		revision string
	}{
		{119, trial, "new"}, {120, enforce, "previous"}, {121, enforce, "previous"},
	} {
		_, live, err := p.effective(tc.at)
		if err != nil || live.Mode != tc.mode || live.Revision != label(tc.revision) {
			t.Fatalf("at %d: %+v, %v", tc.at, live, err)
		}
	}
}

func TestStatusReportsKernelDeadlineInUTC(t *testing.T) {
	now := clockPair{boot: uint64(5 * time.Second), utc: time.Unix(1000, 0).UTC()}
	p := image{key{}: {Mode: trial, Deadline: uint64(10 * time.Second), Revision: label("current")}, key{Lane: 1}: {Mode: observe}}
	got, err := p.status(now)
	if err != nil || got.Mode != "trial" || got.Revision != "current" || got.Deadline == nil || got.Deadline.Unix() != 1005 {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestReplacementStagesRulesAndKeepsItsApprovedFallback(t *testing.T) {
	now := clockPair{100, time.Unix(1000, 0).UTC()}
	expires := now.utc.Add(7 * time.Second)
	oldRules := []egress.Rule{{Address: "127.0.0.1", Port: 443}}
	newRules := []egress.Rule{{Address: "::1", Port: 80, ExpiresAt: &expires}}
	old := egress.Command{Action: "observe", Revision: egress.Revision(oldRules), Rules: oldRules}
	first, err := candidate(old, now)
	if err != nil {
		t.Fatal(err)
	}
	old.Action = "trial"
	first, err = first.change(old, now)
	if err != nil {
		t.Fatal(err)
	}
	old.Action = "confirm"
	first, err = first.change(old, now)
	if err != nil {
		t.Fatal(err)
	}
	replacement := egress.Command{Action: "trial", Revision: egress.Revision(newRules), Rules: newRules}
	second, err := first.change(replacement, now)
	if err != nil {
		t.Fatal(err)
	}
	oldPair := key{Port: 443, Addr: netip.MustParseAddr("127.0.0.1").As16()}
	newPair := key{Port: 80, Addr: netip.IPv6Loopback().As16()}
	if _, active := second[oldPair]; active {
		t.Fatal("retired destination leaked into candidate")
	}
	if v, ok := second[newPair]; !ok || v.Deadline != 100+uint64(7*time.Second) {
		t.Fatalf("missing timed exception: %+v", v)
	}
	expired := now
	expired.boot += uint64(60 * time.Second)
	lane, h, err := second.effective(expired.boot)
	oldPair.Lane = lane
	if _, ok := second[oldPair]; !ok || err != nil || h.Mode != enforce || revision(h.Revision) != old.Revision {
		t.Fatalf("rollback: %d, %+v, %v", lane, h, err)
	}
	replacement.Action = "confirm"
	if _, err := second.change(replacement, expired); err == nil {
		t.Fatal("confirmed expired revision")
	}
}

func TestTrialRejectsChangedRulesBehindTheSameRevision(t *testing.T) {
	now := clockPair{100, time.Unix(1000, 0).UTC()}
	rules := []egress.Rule{{Address: "127.0.0.1", Port: 443}}
	cmd := egress.Command{Action: "observe", Revision: egress.Revision(rules), Rules: rules}
	p, err := candidate(cmd, now)
	if err != nil {
		t.Fatal(err)
	}
	cmd.Action = "trial"
	cmd.Rules = []egress.Rule{{Address: "127.0.0.1", Port: 22}}
	if _, err := p.change(cmd, now); err == nil {
		t.Fatal("accepted mismatched revision and rules")
	}
}
