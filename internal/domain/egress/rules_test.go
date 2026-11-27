package egress

import (
	"errors"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func TestRulesNormalizeConflictAndExpiry(t *testing.T) {
	at := time.Date(2026, 2, 9, 12, 0, 0, 0, time.UTC)
	input := []Rule{{Address: "::ffff:192.0.2.1", Port: 443, ExpiresAt: &at}, {Address: "192.0.2.1", Port: 443, ExpiresAt: &at}}
	rules, err := Normalize(input)
	if err != nil || len(rules) != 1 || rules[0].Address != "192.0.2.1" {
		t.Fatalf("mapped pair: %v, %v", rules, err)
	}
	for _, bad := range [][]Rule{nil, {{Address: "fe80::1%eth0", Port: 443}}, {{Address: "::ffff:0.0.0.0", Port: 443}}, {{Address: "host", Port: 80}}, {{Address: "192.0.2.1"}}, append(input, Rule{Address: "192.0.2.1", Port: 443})} {
		if _, err := Normalize(bad); !errors.Is(err, errs.ErrInvalid) {
			t.Fatalf("invalid rules %#v: %v", bad, err)
		}
	}
	attempts := []Attempt{{Address: "::ffff:192.0.2.1", Port: 443, At: at.Add(-time.Second), Count: 1}, {Address: "192.0.2.1", Port: 443, At: at, Count: 2}, {Address: "invalid", At: at, Count: 3}}
	p, ds := Summarize(rules, attempts, at.Add(-time.Hour), at.Add(time.Hour))
	if p.Allowed != 1 || p.Outside != 2 || p.Unknown != 3 || len(ds) != 1 || ds[0].Count != 3 || len(ds[0].Attempts) != 2 {
		t.Fatalf("preview %#v, groups %#v", p, ds)
	}
}

func TestPreviewKeepsCapturedDestinationsIneligibleForAnAllowlist(t *testing.T) {
	at := time.Now().UTC()
	samples := []Attempt{{Address: "::", Port: 443, Verdict: "outside", Count: 1, At: at}, {Address: "fe80::1", Port: 22, Verdict: "denied", Count: 2, At: at}, {Address: "ff02::1", Port: 80, Verdict: "outside", Count: 3, At: at}, {Address: "192.0.2.7", Port: 0, Verdict: "denied", Count: 4, At: at}}
	rules := []Rule{{Address: "192.0.2.7", Port: 443}}
	p, ds := Summarize(rules, samples, at, at.Add(time.Second))
	if p.Outside != 10 || p.Unknown != 0 || len(ds) != 4 {
		t.Fatalf("preview %v destinations %v", p, ds)
	}
	for _, d := range ds {
		if len(d.Attempts) != 1 || (d.Attempts[0].Verdict != "outside" && d.Attempts[0].Verdict != "denied") {
			t.Fatal(d)
		}
		if _, err := Normalize([]Rule{{Address: d.Address, Port: d.Port}}); !errors.Is(err, errs.ErrInvalid) {
			t.Fatalf("unexpected valid rule %v", d)
		}
	}
}
func TestPartialObservationCanBeReinstalledAndRestoreNeedsCoverage(t *testing.T) {
	if _, err := Prepare("observe", Profile{}, Status{Mode: "observe", IPv4: true}, time.Now()); err != nil {
		t.Fatal(err)
	}
	restore := Command{Action: "restore"}
	if restore.Effective(Status{Mode: "observe"}) || !restore.Effective(Status{Mode: "observe", IPv6: true}) {
		t.Fatal("incorrect restore verification")
	}
}

func TestOnlyUnambiguousUnicastDestinationsCanBeSaved(t *testing.T) {
	for _, address := range []string{"255.255.255.255", "::ffff:255.255.255.255", "::ffff:192.0.2.10%eth0"} {
		t.Run(address, func(t *testing.T) {
			got, err := Normalize([]Rule{{Address: address, Port: 443}})
			if !errors.Is(err, errs.ErrInvalid) {
				t.Fatalf("Normalize(%q) saved %#v: %v", address, got, err)
			}
		})
	}
	for _, address := range []string{"127.0.0.1", "::1", "::ffff:192.0.2.10", "fd00::1"} {
		if _, err := Normalize([]Rule{{Address: address, Port: 65535}}); err != nil {
			t.Fatalf("valid unicast %s: %v", address, err)
		}
	}
}

func TestAddGapKeepsMonotonicGapHistoryUntil(t *testing.T) {
	base := time.Date(2026, 2, 9, 12, 0, 0, 0, time.UTC)
	var h History
	late := base.Add(10 * time.Hour)
	early := base.Add(time.Hour)
	h.AddGap(base, late, 1)
	h.AddGap(base, early, 1)
	for i := range MaxEvidence {
		ts := base.Add(time.Duration(i+2) * time.Minute)
		h.AddGap(ts, ts, 0)
	}
	if !h.GapHistoryUntil.Equal(late) {
		t.Fatalf("GapHistoryUntil = %v, want %v (must not move backwards)", h.GapHistoryUntil, late)
	}
}
