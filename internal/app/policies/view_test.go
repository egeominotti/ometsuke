package policies

import (
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
	"strings"
	"testing"
	"time"
)

func TestEvidenceBelongsToThisLoad(t *testing.T) {
	at := time.Unix(210000000, 0).UTC()
	p := policy.Policy{Name: "p", Session: "session", Copy: &policy.Copy{Spec: policy.Spec{Name: "p", Actions: []string{"Sigkill"}}, Hash: "hash", LoadedAt: at, CheckedAt: at, Binding: policy.LoadBinding{Hash: "hash", Session: "session", PolicyID: 8, Domain: "grpc"}}, Status: &policy.Status{ID: 8, Domain: "grpc", Name: "p", Mode: policy.Watch, State: policy.Enabled, Hooks: []policy.Hook{{Description: "h", State: policy.HookLoaded}}, Counters: policy.Counters{MonitorSignal: 2}}}
	entry := func(when time.Time, action ledger.Action, bin, args string) ledger.Entry {
		return ledger.Entry{At: when, Policy: "p", Node: "lab", Action: action, Process: ledger.ProcessRef{Binary: bin, Args: args}}
	}
	rows := []ledger.Entry{entry(at.Add(time.Second), ledger.ActionSigkill, "/bin/one", "new"), entry(at, ledger.ActionOverride, "/bin/one", ""), entry(at, "post", "/bin/post", ""), entry(at.Add(-time.Second), ledger.ActionSigkill, "/bin/old", "")}
	ev := matches(p, rows)
	if len(ev.rows) != 2 || ev.rows[0].Command != "/bin/one new" || len(ev.programs) != 1 || ev.programs[0].Seen != "seen 2 times" {
		t.Fatalf("evidence = %+v", ev)
	}
	v := policyDetail(p, ev)
	if !v.CanEnforce || v.Would.Title != "While it watched it would have acted 2 times" || len(v.Proof) != 5 || !v.Proof[0].Done || !v.Proof[1].Done || v.Proof[4].Done {
		t.Errorf("detail = %+v", v)
	}
	preview := enforcePreview(p, ev, at.Add(48*time.Hour), "ada")
	if preview.SealedAs != "ada" || preview.Warning == nil || len(preview.Warning.Rows) != 1 || preview.Facts[0].Value != "2 days, 1 of 1 hooks attached" {
		t.Errorf("preview = %+v", preview)
	}
	p.Status.Counters = policy.Counters{}
	preview = enforcePreview(p, matches(p, nil), at, "ada")
	if !preview.CanEnforce || preview.Warning == nil || !strings.Contains(preview.Warning.Title, "It has not matched anything") {
		t.Errorf("unmatched preview = %+v", preview)
	}
	p.Status.ID++
	if e := matches(p, rows); len(e.rows) != 0 {
		t.Errorf("replaced policy claims prior commands: %+v", e)
	}
	if v := policyDetail(p, matches(p, rows)); v.Text != "" || v.CanEnforce {
		t.Errorf("replaced policy = %+v", v)
	}
}
