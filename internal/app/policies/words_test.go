package policies

import (
	"github.com/egeominotti/ometsuke/internal/domain/policy"
	"strings"
	"testing"
)

func TestPolicySummaryContract(t *testing.T) {
	for _, tc := range []struct {
		in   []string
		want string
	}{
		{nil, "No policy is known to this host."},
		{[]string{"watching"}, "One policy is known to this host. One watches."},
		{[]string{"enforcing", "watching", "watching", "partly attached", "not loaded", "unproven"}, "Six policies are known to this host. One enforces, two watch, one is only partly attached, one failed to load, and one has never been loaded."},
	} {
		var rows []Row
		for _, st := range tc.in {
			rows = append(rows, Row{Standing: st})
		}
		got := summary(rows)
		if got.Plain() != tc.want {
			t.Errorf("summary = %q", got.Plain())
		}
		if len(rows) == 6 && (len(got) < 2 || got[1].Kind != "strong" || got[1].Text != "One enforces") {
			t.Errorf("enforcing clause = %+v", got)
		}
	}
}

func TestPolicyRowWords(t *testing.T) {
	long := strings.Repeat("é", 118) + "\n\x1b12"
	for _, tc := range []struct {
		p                      policy.Policy
		hooks, note, did, next string
	}{
		{policy.Policy{Name: "p", Copy: &policy.Copy{}}, "not loaded yet", "never ran on a kernel", "Nothing yet", "Load it in watch mode"},
		{policy.Policy{Name: "p", Status: &policy.Status{State: policy.LoadError, Error: long}}, "0 of 0", "load failed: " + string([]rune(long)[:120]), "Nothing, it never ran", "Read the error"},
		{policy.Policy{Name: "p", Status: &policy.Status{State: policy.PartlyEnabled, Hooks: []policy.Hook{{Description: "h", State: policy.HookNotFound}}}}, "0 of 1", "h is not in this kernel", "Nothing yet", "See what is not covered"},
		{policy.Policy{Name: "p", Status: &policy.Status{State: policy.Enabled, Mode: policy.WatchOnly, Hooks: []policy.Hook{{Description: "h", State: policy.HookLoaded}}, Counters: policy.Counters{Post: 22}}}, "1 of 1", "h", "22 entries, no actions", "Open"},
	} {
		r := rowOf(tc.p)
		if r.Hooks != tc.hooks || r.HookNote != tc.note || r.Did != tc.did || r.Next.Label != tc.next {
			t.Errorf("row = %+v", r)
		}
	}
	for bytes, want := range map[uint64]string{0: "0", 212000: "212 kB", 1100000: "1.1 MB"} {
		if got := memory(bytes); got != want {
			t.Errorf("%d = %q", bytes, got)
		}
	}
}
