package policy_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

func watching() policy.Policy {
	at := time.Unix(1, 0)
	return policy.Policy{Name: "watched", Session: "session", Copy: &policy.Copy{
		Spec: policy.Spec{Name: "watched", Actions: []string{"Sigkill"}}, CheckedAt: at, LoadedAt: at,
		Hash: "hash", Binding: policy.LoadBinding{Session: "session", PolicyID: 1, Domain: "grpc", Hash: "hash"},
	}, Status: &policy.Status{ID: 1, Domain: "grpc", Name: "watched", State: "enabled", Mode: "watch", Hooks: []policy.Hook{{State: "loaded"}}}}
}

func TestLookupUsesTheFullDNSName(t *testing.T) {
	label := strings.Repeat("a", 63)
	full := label + "." + label + "." + label + "." + strings.Repeat("a", 61)
	for _, name := range []string{"owned.policy", label + ".department", full} {
		if !policy.LookupName(name) {
			t.Errorf("valid policy lookup rejected %q", name)
		}
	}
	for _, name := range []string{"", "a..b", "namespace.-a", label + "a", full + "a"} {
		if policy.LookupName(name) {
			t.Errorf("invalid policy lookup accepted %q", name)
		}
	}
}

func TestStandingAndEnforcementProof(t *testing.T) {
	for _, tt := range []struct {
		name     string
		change   func(*policy.Policy)
		standing policy.Standing
		why      policy.Refusal
	}{
		{"ready even before match", func(p *policy.Policy) {}, "watching", ""},
		{"copy only", func(p *policy.Policy) { p.Status = nil; p.Copy.LoadedAt = time.Time{} }, "unproven", "not-loaded"},
		{"lost after load", func(p *policy.Policy) { p.Status = nil }, "not loaded", "not-loaded"},
		{"external", func(p *policy.Policy) { p.Copy = nil }, "watching", "no-copy"},
		{"never loaded here", func(p *policy.Policy) { p.Copy.LoadedAt = time.Time{} }, "watching", "not-loaded"},
		{"invalid text", func(p *policy.Policy) { p.Copy.Problems = []policy.Problem{{Message: "invalid"}} }, "watching", "not-loaded"},
		{"watch only", func(p *policy.Policy) { p.Status.Mode = "watch-only" }, "watching", "no-actions"},
		{"only records", func(p *policy.Policy) { p.Copy.Spec.Actions = []string{"Post"} }, "watching", "no-actions"},
		{"load error", func(p *policy.Policy) { p.Status.State = "load-error" }, "not loaded", "not-loaded"},
		{"error", func(p *policy.Policy) { p.Status.State = "error" }, "not loaded", "not-loaded"},
		{"partly attached", func(p *policy.Policy) { p.Status.State = "partly-enabled" }, "partly attached", "hooks-missing"},
		{"missing", func(p *policy.Policy) { p.Status.Hooks[0].State = "not-found" }, "partly attached", "hooks-missing"},
		{"no hooks known", func(p *policy.Policy) { p.Status.Hooks = nil }, "watching", "hooks-missing"},
		{"already enforcing", func(p *policy.Policy) { p.Status.Mode = "enforce" }, "enforcing", "not-watching"},
		{"unknown mode", func(p *policy.Policy) { p.Status.Mode = "unknown" }, "watching", "not-watching"},
		{"disabled", func(p *policy.Policy) { p.Status.State = "disabled" }, "disabled", "not-loaded"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p := watching()
			tt.change(&p)
			if got := p.Standing(); got != tt.standing {
				t.Errorf("standing = %q, want %q", got, tt.standing)
			}
			if ok, why := p.CanEnforce(); ok != (tt.why == "") || why != tt.why {
				t.Errorf("CanEnforce = %t, %q, want refusal %q", ok, why, tt.why)
			}
		})
	}
}

func TestTheFiveProofSteps(t *testing.T) {
	p := watching()
	p.Status = nil
	p.Copy.LoadedAt = time.Time{}
	want := []policy.ProofStep{{Kind: "schema", Done: true}, {Kind: "loaded"}, {Kind: "hooks"}, {Kind: "matched"}, {Kind: "sealed"}}
	if got := p.Proof(); !reflect.DeepEqual(got, want) {
		t.Fatalf("before load: %+v", got)
	}
	p = watching()
	p.Status.Counters.MonitorSignal = 2
	want[1].Done = true
	want[2].Done = true
	want[3].Done = true
	if got := p.Proof(); !reflect.DeepEqual(got, want) {
		t.Fatalf("after matching in watch: %+v", got)
	}
	p.Status.Mode = "enforce"
	seal := approved(t)
	p.Copy.Enforce = &seal
	want[4].Done = true
	if got := p.Proof(); !reflect.DeepEqual(got, want) {
		t.Fatalf("after sealing: %+v", got)
	}
}

func approved(t *testing.T) audit.Seal {
	t.Helper()
	seal, err := audit.NewSeal(audit.Operator("ada"), time.Unix(1, 0), audit.Approved, "Run the lab check", "")
	if err != nil {
		t.Fatal(err)
	}
	return seal
}

func TestChangesRequireAnApprovalAndExactTarget(t *testing.T) {
	p := watching()
	seal := approved(t)
	for _, name := range []string{"Watched", "watched "} {
		if _, err := policy.NewModeChange(p, "enforce", seal, name); !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("name %q: %v", name, err)
		}
	}
	if _, err := policy.NewModeChange(p, "watch-only", seal, p.Name); !errors.Is(err, errs.ErrInvalid) {
		t.Errorf("target mode: %v", err)
	}
	if _, err := policy.NewModeChange(p, "watch", seal, p.Name); !errors.Is(err, errs.ErrConflict) {
		t.Errorf("already watching: %v", err)
	}
	if _, err := policy.NewModeChange(p, "enforce", seal, p.Name); err != nil {
		t.Fatalf("approved: %v", err)
	}
	if _, err := policy.NewLoad(p.Copy.Spec, nil, seal); err != nil {
		t.Fatalf("load: %v", err)
	}
	if _, err := policy.NewLoad(p.Copy.Spec, []policy.Problem{{Message: "bad text"}}, seal); !errors.Is(err, errs.ErrInvalid) {
		t.Errorf("invalid text: %v", err)
	}
	for _, invalid := range []audit.Seal{{}, {Verdict: audit.Rejected}, {Verdict: audit.Approved, By: audit.Agent("agent"), Reason: "automatic"}} {
		if _, err := policy.NewModeChange(p, "enforce", invalid, p.Name); !errors.Is(err, errs.ErrSealRequired) {
			t.Errorf("invalid mode seal: %v", err)
		}
		if _, err := policy.NewLoad(p.Copy.Spec, nil, invalid); !errors.Is(err, errs.ErrSealRequired) {
			t.Errorf("invalid load seal: %v", err)
		}
	}
	p.Status.Hooks = nil
	if _, err := policy.NewModeChange(p, "enforce", seal, p.Name); !errors.Is(err, errs.ErrConflict) || !strings.Contains(err.Error(), "hooks-missing") {
		t.Errorf("missing proof: %v", err)
	}
}

func TestDescribeNamesTheHooksAndActions(t *testing.T) {
	s := policy.Spec{Hooks: []policy.HookDecl{{Call: "tcp_connect"}}}
	for _, tt := range []struct {
		actions []string
		want    string
	}{
		{nil, "Records tcp_connect."}, {[]string{"Sigkill"}, "Kills the process on tcp_connect, in enforce mode."},
		{[]string{"Override"}, "Refuses the operation on tcp_connect, in enforce mode."},
		{[]string{"Sigkill", "Override"}, "Kills the process and refuses the operation on tcp_connect, in enforce mode."},
		{[]string{"Set"}, "Acts on tcp_connect, in enforce mode."},
	} {
		s.Actions = tt.actions
		if got := policy.Describe(s); got != tt.want {
			t.Errorf("%v: %q", tt.actions, got)
		}
	}
	s.Actions = nil
	s.Hooks = []policy.HookDecl{{Call: "a"}, {Call: "b"}, {Call: "c"}, {Call: "d"}, {Call: "e"}}
	if got := policy.Describe(s); got != "Records a, b, c, and 2 more." {
		t.Errorf("five hooks: %q", got)
	}
}
