package catalog_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/catalog"
	"go.yaml.in/yaml/v4"
)

type parsedPolicy struct {
	Metadata struct {
		Name string `yaml:"name"`
	} `yaml:"metadata"`
	Spec struct {
		Options []struct {
			Name  string `yaml:"name"`
			Value string `yaml:"value"`
		} `yaml:"options"`
		KProbes []parsedKProbe `yaml:"kprobes"`
	} `yaml:"spec"`
}

type parsedKProbe struct {
	Call    string `yaml:"call"`
	Syscall *bool  `yaml:"syscall"`
	Ignore  *struct {
		CallNotFound bool `yaml:"callNotFound"`
	} `yaml:"ignore"`
	Args []struct {
		Index int    `yaml:"index"`
		Type  string `yaml:"type"`
	} `yaml:"args"`
	Data []struct {
		Index int    `yaml:"index"`
		Type  string `yaml:"type"`
	} `yaml:"data"`
	Selectors []struct {
		MatchBinaries []struct {
			Operator string   `yaml:"operator"`
			Values   []string `yaml:"values"`
		} `yaml:"matchBinaries"`
		MatchArgs []struct {
			Index    int      `yaml:"index"`
			Operator string   `yaml:"operator"`
			Values   []string `yaml:"values"`
		} `yaml:"matchArgs"`
		MatchActions []struct {
			Action string `yaml:"action"`
		} `yaml:"matchActions"`
		MatchReturnActions []struct {
			Action string `yaml:"action"`
		} `yaml:"matchReturnActions"`
	} `yaml:"selectors"`
}

func TestLoadCuratedCatalog(t *testing.T) {
	store, err := catalog.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	pols := store.Policies()
	if len(pols) != 116 {
		t.Fatalf("policies = %d, want 116", len(pols))
	}
	hardening := 0
	for _, p := range pols {
		if p.ID == "" || p.Name == "" || p.Title == "" || p.Category == "" || p.Summary == "" || p.YAML == "" {
			t.Errorf("incomplete policy template: %+v", p)
		}
		if p.Mode != "monitor" {
			t.Errorf("policy %s mode = %q, want monitor", p.Name, p.Mode)
		}
		if p.Category == "kernel-hardening" {
			hardening++
		}
	}
	if hardening < 24 {
		t.Fatalf("kernel-hardening policies = %d, want >= 24", hardening)
	}
	packs := store.Packs()
	if len(packs) != 7 {
		t.Fatalf("packs = %d, want 7", len(packs))
	}
	graphs := store.Graphs()
	if len(graphs) != 17 {
		t.Fatalf("graphs = %d, want 17", len(graphs))
	}
	for _, g := range graphs {
		if g.ID == "" || g.Name == "" || g.Title == "" || g.Summary == "" || g.Revision < 1 || g.YAML == "" || len(g.RequiredPolicies) == 0 || len(g.MitreTechniques) == 0 {
			t.Errorf("incomplete graph template: %+v", g)
		}
	}
}

func TestCuratedPolicySafetyLimits(t *testing.T) {
	store, err := catalog.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	forbiddenActions := []string{"Sigkill", "Override", "Signal", "NotifyEnforcer", "Set"}
	pathArgTypes := []string{"file", "filename", "path", "dentry", "linux_binprm"}
	optionalSyscalls := []string{"sys_chmod", "sys_fchmodat2", "sys_chown", "sys_lchown"}

	for _, p := range store.Policies() {
		var doc parsedPolicy
		if err := yaml.Unmarshal([]byte(p.YAML), &doc); err != nil {
			t.Fatalf("unmarshal policy %s: %v", p.ID, err)
		}
		hasMonitor := false
		for _, opt := range doc.Spec.Options {
			if opt.Name == "policy-mode" && opt.Value == "monitor" {
				hasMonitor = true
			}
		}
		if !hasMonitor {
			t.Errorf("policy %s missing explicit policy-mode: monitor option", p.ID)
		}
		for i, kp := range doc.Spec.KProbes {
			if kp.Syscall == nil {
				t.Errorf("policy %s kprobe[%d] (%s) must declare syscall explicitly", p.ID, i, kp.Call)
			}
			if slices.Contains(optionalSyscalls, kp.Call) && (kp.Ignore == nil || !kp.Ignore.CallNotFound) {
				t.Errorf("policy %s kprobe[%d] (%s) must set ignore.callNotFound: true for cross-arch/kernel portability", p.ID, i, kp.Call)
			}
			if len(kp.Args)+len(kp.Data) > 5 {
				t.Errorf("policy %s kprobe[%d] (%s) has %d args+data, max 5", p.ID, i, kp.Call, len(kp.Args)+len(kp.Data))
			}
			if len(kp.Selectors) > 5 {
				t.Errorf("policy %s kprobe[%d] (%s) has %d selectors, max 5", p.ID, i, kp.Call, len(kp.Selectors))
			}
			argTypes := make(map[int]string, len(kp.Args))
			for _, a := range kp.Args {
				argTypes[a.Index] = a.Type
			}
			if p.ID == "net-high-port-listen" && kp.Call == "security_socket_listen" && argTypes[0] != "socket" {
				t.Errorf("policy %s must declare args[0] type socket for struct socket *, got %q", p.ID, argTypes[0])
			}
			for j, sel := range kp.Selectors {
				if len(sel.MatchBinaries) > 1 {
					t.Errorf("policy %s kprobe[%d] selector[%d] has %d matchBinaries entries, max 1", p.ID, i, j, len(sel.MatchBinaries))
				}
				if len(sel.MatchArgs) > 5 {
					t.Errorf("policy %s kprobe[%d] selector[%d] has %d matchArgs, max 5", p.ID, i, j, len(sel.MatchArgs))
				}
				if len(sel.MatchActions) > 3 {
					t.Errorf("policy %s kprobe[%d] selector[%d] has %d actions, max 3", p.ID, i, j, len(sel.MatchActions))
				}
				for _, ma := range sel.MatchArgs {
					limit := 4
					if slices.Contains(pathArgTypes, argTypes[ma.Index]) {
						limit = 8
					}
					if len(ma.Values) > limit {
						t.Errorf("policy %s kprobe[%d] (%s) selector[%d] matchArgs idx=%d (%s) has %d values, max %d",
							p.ID, i, kp.Call, j, ma.Index, argTypes[ma.Index], len(ma.Values), limit)
					}
				}
				for _, act := range append(slices.Clone(sel.MatchActions), sel.MatchReturnActions...) {
					if slices.Contains(forbiddenActions, act.Action) {
						t.Errorf("policy %s kprobe[%d] selector[%d] uses forbidden enforcement action %q", p.ID, i, j, act.Action)
					}
				}
			}
			if p.ID == "esc-setuid-change" && (kp.Call == "sys_setreuid" || kp.Call == "sys_setresuid") {
				var matchedIdx0, matchedIdx1 bool
				for _, sel := range kp.Selectors {
					for _, ma := range sel.MatchArgs {
						if ma.Index == 0 && slices.Contains(ma.Values, "0") {
							matchedIdx0 = true
						}
						if ma.Index == 1 && slices.Contains(ma.Values, "0") {
							matchedIdx1 = true
						}
					}
				}
				if !matchedIdx0 || !matchedIdx1 {
					t.Errorf("policy %s %s must match both ruid (index 0) and euid (index 1) == 0", p.ID, kp.Call)
				}
			}
		}
	}
}

func TestCuratedGraphsRequiredPoliciesConsistency(t *testing.T) {
	store, err := catalog.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	pols := make(map[string]parsedPolicy, len(store.Policies()))
	polNames := make(map[string]string, len(store.Policies()))
	for _, p := range store.Policies() {
		var doc parsedPolicy
		if err := yaml.Unmarshal([]byte(p.YAML), &doc); err != nil {
			t.Fatalf("unmarshal policy %s: %v", p.ID, err)
		}
		pols[p.ID] = doc
		polNames[p.ID] = p.Name
	}

	for _, g := range store.Graphs() {
		for _, pid := range g.RequiredPolicies {
			doc, ok := pols[pid]
			if !ok {
				t.Errorf("graph %s requires unknown policy %q", g.ID, pid)
				continue
			}
			name := polNames[pid]
			if strings.Contains(g.YAML, name) {
				continue
			}
			hookMatched := false
			for _, kp := range doc.Spec.KProbes {
				if kp.Call != "" && strings.Contains(g.YAML, `hook == "`+kp.Call+`"`) {
					hookMatched = true
					break
				}
			}
			if !hookMatched {
				t.Errorf("graph %s declares requiredPolicy %q (%s) without referencing its policy name or hook", g.ID, pid, name)
			}
		}
		if g.ID == "reverse-shell" {
			revPol := pols["reverse-shell"]
			for _, kp := range revPol.Spec.KProbes {
				for _, sel := range kp.Selectors {
					for _, mb := range sel.MatchBinaries {
						for _, bin := range mb.Values {
							if !strings.Contains(g.YAML, `"`+bin+`"`) {
								t.Errorf("graph reverse-shell missing binary %q present in policies/reverse-shell.yaml", bin)
							}
						}
					}
				}
			}
		}
	}
}
