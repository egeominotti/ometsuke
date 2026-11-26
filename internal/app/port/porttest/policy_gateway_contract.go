package porttest

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

// LabPolicies holds the two validated fixtures, rewritten to monitor mode.
type LabPolicies struct{ Watch, Enforce string }

const LabWatch = "ometsuke-lab-watch"
const LabEnforce = "ometsuke-lab-enforce"

// RunPolicyGatewayContract only removes policies it successfully added.
func RunPolicyGatewayContract(t *testing.T, gw port.PolicyGateway, lab LabPolicies, allowEnforce bool) {
	t.Helper()
	runGatewayContract(t, gw, lab, allowEnforce, false)
}

// RunFakePolicyGatewayContract also verifies an enforce request for a
// watch-only policy. No live test sends that request.
func RunFakePolicyGatewayContract(t *testing.T, gw port.PolicyGateway, lab LabPolicies) {
	t.Helper()
	runGatewayContract(t, gw, lab, true, true)
}

func runGatewayContract(t *testing.T, gw port.PolicyGateway, lab LabPolicies, allowEnforce, fake bool) {
	t.Helper()
	ctx := t.Context()
	const missing = "ometsuke-lab-absent-probe-9"
	list := func(t *testing.T) []policy.Status {
		t.Helper()
		rows, err := gw.Policies(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	has := func(rows []policy.Status, name string) bool {
		return slices.ContainsFunc(rows, func(p policy.Status) bool { return p.Name == name })
	}
	for _, p := range list(t) {
		if p.Name == LabWatch || p.Name == LabEnforce || p.Name == missing {
			t.Fatalf("lab policy name already in use: %s", p.Name)
		}
	}
	add := func(name, text string) func() {
		t.Helper()
		if err := gw.AddPolicy(ctx, text); err != nil {
			t.Fatal(err)
		}
		active := true
		remove := func() {
			t.Helper()
			if active {
				if err := gw.DeletePolicy(context.Background(), name); err != nil {
					t.Errorf("remove %s: %v", name, err)
					return
				}
				active = false
			}
		}
		t.Cleanup(remove)
		return remove
	}
	check := func(t *testing.T, name string, m policy.Mode, call string) {
		t.Helper()
		for _, p := range list(t) {
			if p.Name != name {
				continue
			}
			wantHook := policy.Hook{Section: "kprobes", Description: call, State: policy.HookLoaded}
			if p.State != policy.Enabled || p.Mode != m || p.Domain != "grpc" || p.Error != "" || !slices.Equal(p.Hooks, []policy.Hook{wantHook}) || p.Counters != (policy.Counters{}) {
				t.Fatalf("%s: state=%s mode=%s domain=%q hooks=%+v counters=%+v error=%q", name, p.State, p.Mode, p.Domain, p.Hooks, p.Counters, p.Error)
			}
			return
		}
		t.Fatalf("policy %s missing", name)
	}
	removeWatch := add(LabWatch, lab.Watch)
	check(t, LabWatch, policy.WatchOnly, "tcp_connect")
	removeMarker := add(LabEnforce, lab.Enforce)
	check(t, LabEnforce, policy.Watch, "security_file_open")
	refused := func(t *testing.T, err error, detail string) {
		t.Helper()
		_, got, _ := errs.Words(err)
		if !errors.Is(err, errs.ErrUnavailable) || got != detail {
			t.Fatalf("refusal = %v (%q), want %q", err, got, detail)
		}
	}
	refused(t, gw.AddPolicy(ctx, lab.Watch), "failed to add tracing policy {ometsuke-lab-watch  grpc}, a sensor collection with the key already exists")
	refused(t, gw.SetPolicyMode(ctx, LabWatch, policy.Watch), "cannot set policy mode on a policy that is monitor only")
	for _, err := range []error{gw.DeletePolicy(ctx, missing), gw.SetPolicyMode(ctx, missing, policy.Watch)} {
		if !errors.Is(err, errs.ErrNotFound) {
			t.Fatalf("missing policy = %v", err)
		}
	}
	if err := gw.SetPolicyMode(ctx, LabWatch, policy.WatchOnly); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("watch-only target = %v", err)
	}
	t.Run("WatchOnlyRefusesEnforce", func(t *testing.T) {
		if !fake {
			t.Skip("enforce on a watch-only policy is exercised on fakes")
		}
		refused(t, gw.SetPolicyMode(ctx, LabWatch, policy.Enforce), "cannot set policy mode on a policy that is monitor only")
	})
	t.Run("ChangeMode", func(t *testing.T) {
		if !allowEnforce {
			t.Skip("requires approval to request enforce")
		}
		for _, mode := range []policy.Mode{policy.Enforce, policy.Watch} {
			if err := gw.SetPolicyMode(ctx, LabEnforce, mode); err != nil {
				t.Fatal(err)
			}
			check(t, LabEnforce, mode, "security_file_open")
		}
	})
	removeMarker()
	removeWatch()
	rows := list(t)
	if has(rows, LabWatch) || has(rows, LabEnforce) {
		t.Fatal("deleted lab policies are still listed")
	}
}
