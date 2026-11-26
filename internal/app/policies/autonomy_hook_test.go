package policies

import (
	"slices"
	"testing"

	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

func TestDelegationReadbackRequiresTheSingleExactTemplateHook(t *testing.T) {
	w := assignedPolicy{Name: "managed", ID: 7}
	for _, m := range []policy.Mode{observeMode, policy.Watch, policy.Enforce} {
		want := "security_socket_connect"
		kernelMode := m
		if m == observeMode {
			want = "tcp_connect"
			kernelMode = policy.WatchOnly
		}
		valid := policy.Hook{Section: "kprobes", Index: 0, State: policy.HookLoaded, Description: want}
		row := policy.Status{Name: w.Name, ID: w.ID, Domain: grpcDomain, State: policy.Enabled, Mode: kernelMode, Hooks: []policy.Hook{valid}}
		if !matchesPolicy(&row, w, m) {
			t.Fatal("exact readback refused")
		}
		for _, change := range []func(*policy.Status){
			func(s *policy.Status) { s.Hooks[0].Description = "another_call" },
			func(s *policy.Status) { s.Hooks[0].Section = "lsmhooks" },
			func(s *policy.Status) { s.Hooks[0].Index = 1 },
			func(s *policy.Status) { s.Hooks = append(s.Hooks, s.Hooks[0]) },
		} {
			changed := row
			changed.Hooks = slices.Clone(row.Hooks)
			change(&changed)
			if matchesPolicy(&changed, w, m) {
				t.Errorf("%s accepted foreign shape %+v", m, changed.Hooks)
			}
		}
	}
}
