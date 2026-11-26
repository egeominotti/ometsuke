package policyschema_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/policyschema"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

func fixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("../../../testdata/policies", name+".yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestParseLabPolicies(t *testing.T) {
	schema := policyschema.New()
	for _, tt := range []struct {
		name, call, action string
		enforces           bool
	}{
		{"ometsuke-lab-watch", "tcp_connect", "Post", false}, {"ometsuke-lab-enforce", "security_file_open", "Sigkill", true},
	} {
		text := fixture(t, tt.name)
		s, problems := schema.Parse(text)
		if len(problems) > 0 {
			t.Fatalf("%s: %+v", tt.name, problems)
		}
		if s.Text != text || s.Name != tt.name || !reflect.DeepEqual(s.Hooks, []policy.HookDecl{{Section: "kprobes", Call: tt.call}}) ||
			!reflect.DeepEqual(s.Actions, []string{tt.action}) || s.Enforces() != tt.enforces || s.Lines != len(strings.Split(strings.TrimSuffix(text, "\n"), "\n")) {
			t.Errorf("%s = %+v", tt.name, s)
		}
		if tt.enforces && s.Description != "Kills a process that opens /tmp/ometsuke-lab/marker. Lab only." {
			t.Errorf("description = %q", s.Description)
		}
	}
}

func TestPolicyProblems(t *testing.T) {
	schema := policyschema.New()
	watch := fixture(t, "ometsuke-lab-watch")
	for _, tt := range []struct{ name, text, path, message string }{
		{"operator", fixture(t, "bad-operator"), "operator", ""},
		{"mixed hooks", fixture(t, "two-sections"), "spec", "one kind of hook per policy"},
		{"name", strings.Replace(watch, "name: ometsuke-lab-watch", "name: Bad_Name", 1), "name", ""},
		{"two documents", watch + "---\n" + watch, "", "one document"},
		{"wrong kind", strings.Replace(watch, "kind: TracingPolicy", "kind: Pod", 1), "kind", "TracingPolicy"},
		{"namespaced", strings.Replace(watch, "kind: TracingPolicy", "kind: TracingPolicyNamespaced", 1), "kind", "needs Kubernetes"},
		{"large", strings.Repeat("a", 300*1024), "", "256 KiB"},
		{"invalid", "{{{", "", ""},
		{"standalone", strings.Replace(watch, "  options:", "  podSelector: {}\n  options:", 1), "podSelector", "Kubernetes"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			spec, ps := schema.Parse(tt.text)
			if len(ps) != 1 || !strings.HasSuffix(ps[0].Path, tt.path) || !strings.Contains(ps[0].Message, tt.message) {
				t.Fatalf("problems: %+v", ps)
			}
			if tt.name == "invalid" && !reflect.DeepEqual(spec, policy.Spec{}) {
				t.Errorf("invalid YAML yielded %+v", spec)
			}
			if _, err := schema.InWatch(tt.text); err == nil {
				t.Error("invalid text prepared for loading")
			}
		})
	}
}

func TestMonitorModeKeepsOtherOptions(t *testing.T) {
	schema := policyschema.New()
	base := fixture(t, "ometsuke-lab-watch")
	for _, options := range []string{"", "  options:\n    - {name: disable-kprobe-multi, value: '1'}\n    - {name: policy-mode, value: enforce}\n    - {name: policy-mode, value: monitor}\n"} {
		input := strings.Replace(base, "  options:\n    - {name: policy-mode, value: monitor}\n", options, 1)
		got, err := schema.InWatch(input)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Count(got, "policy-mode") != 1 || !strings.Contains(got, "monitor") || strings.Contains(got, "value: enforce") {
			t.Errorf("options in %q", got)
		}
		if options != "" && !strings.Contains(got, "disable-kprobe-multi") {
			t.Error("lost other option")
		}
		if _, ps := schema.Parse(got); len(ps) > 0 {
			t.Errorf("monitor policy: %+v", ps)
		}
	}
}

func TestSchemaContract(t *testing.T) {
	porttest.RunPolicySchemaContract(t, policyschema.New(), []porttest.SchemaExample{
		{Text: fixture(t, "ometsuke-lab-watch"), Name: "ometsuke-lab-watch", Call: "tcp_connect", Action: "Post"},
		{Text: fixture(t, "ometsuke-lab-enforce"), Name: "ometsuke-lab-enforce", Call: "security_file_open", Action: "Sigkill"},
	})
}

func TestOnlyReferencedSelectorMacrosContributeActions(t *testing.T) {
	text := `apiVersion: cilium.io/v1alpha1
kind: TracingPolicy
metadata: {name: observed}
spec:
  selectorsMacros:
    used: {matchReturnActions: [{action: Post}]}
    unused: {matchActions: [{action: Signal}]}
  kprobes:
    - call: tcp_connect
      syscall: false
      selectors: [{macros: [used]}]
`
	spec, ps := policyschema.New().Parse(text)
	if len(ps) > 0 || spec.Enforces() || !reflect.DeepEqual(spec.Actions, []string{"Post"}) {
		t.Fatalf("actions = %v; problems = %v", spec.Actions, ps)
	}
}

func TestHookDescriptions(t *testing.T) {
	for _, tt := range []struct{ section, hook, call string }{
		{"fentries", "{call: tcp_connect, syscall: false}", "tcp_connect"},
		{"lsmhooks", "{hook: file_open}", "file_open"},
		{"tracepoints", "{subsystem: sched, event: sched_process_exec}", "sched/sched_process_exec"},
		{"uprobes", "{path: /bin/example, symbols: [main]}", "/bin/example:main"},
		{"usdts", "{path: /bin/example, provider: example, name: request}", "/bin/example:example:request"},
	} {
		text := "apiVersion: cilium.io/v1alpha1\nkind: TracingPolicy\nmetadata: {name: example}\nspec:\n  " + tt.section + ": [" + tt.hook + "]\n"
		spec, ps := policyschema.New().Parse(text)
		if len(ps) > 0 || !reflect.DeepEqual(spec.Hooks, []policy.HookDecl{{Section: tt.section, Call: tt.call}}) {
			t.Errorf("%s: %+v, %+v", tt.section, spec.Hooks, ps)
		}
	}
}

func TestASchemaProblemKeepsTheOperatorsNamedCopy(t *testing.T) {
	text := fixture(t, "bad-operator")
	spec, problems := policyschema.New().Parse(text)
	if len(problems) == 0 || spec.Name != "bad-operator" || spec.Text != text {
		t.Fatalf("named import = %q with %v problems; kept original = %t", spec.Name, len(problems), spec.Text == text)
	}
}

func TestPolicySchemaRunsEmbeddedValidationRules(t *testing.T) {
	text := strings.Replace(fixture(t, "ometsuke-lab-watch"), "      syscall: false", "      syscall: false\n      return: true", 1)
	_, problems := policyschema.New().Parse(text)
	if len(problems) != 1 || problems[0].Path != "/spec/kprobes/0" || !strings.Contains(problems[0].Message, "ReturnArg") {
		t.Fatalf("return without argument = %+v", problems)
	}
}
