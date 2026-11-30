package policyschema

import (
	"slices"
	"strings"
	"testing"
)

func TestAddBinaryAllowlistDoesNotMutateFollowChildrenSelector(t *testing.T) {
	raw := `apiVersion: cilium.io/v1alpha1
kind: TracingPolicy
metadata:
  name: follow-children-test
spec:
  kprobes:
    - call: sys_execve
      syscall: true
      selectors:
        - matchBinaries:
            - operator: In
              values:
                - /usr/bin/existing
              followChildren: true
          matchActions:
            - action: NoPost
`
	out, _, err := AddBinaryAllowlist(raw, "/usr/bin/good")
	if err != nil {
		t.Fatalf("AddBinaryAllowlist: %v", err)
	}
	// Existing followChildren block must NOT be mutated; a fresh leading NoPost selector must be prepended.
	if strings.Count(out, "matchBinaries:") != 2 {
		t.Fatalf("expected separate selector prepended rather than mutating followChildren selector:\n%s", out)
	}
	if !strings.Contains(out, "/usr/bin/good") {
		t.Fatalf("missing /usr/bin/good in output:\n%s", out)
	}
}

func TestParseExpandsNestedSelectorMacros(t *testing.T) {
	raw := `apiVersion: cilium.io/v1alpha1
kind: TracingPolicy
metadata:
  name: nested-macro-test
spec:
  selectorsMacros:
    innerKill:
      matchActions:
        - action: Sigkill
    outerMacro:
      macros:
        - innerKill
  kprobes:
    - call: sys_execve
      syscall: true
      selectors:
        - macros:
            - outerMacro
`
	s, ps := New().Parse(raw)
	if len(ps) != 0 {
		t.Fatalf("unexpected problems: %+v", ps)
	}
	if !slices.Contains(s.Actions, "Sigkill") {
		t.Fatalf("Actions = %v, want Sigkill detected through nested macro", s.Actions)
	}
}
