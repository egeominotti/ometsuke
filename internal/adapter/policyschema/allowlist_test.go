package policyschema_test

import (
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/policyschema"
)

const samplePolicy = `apiVersion: cilium.io/v1alpha1
kind: TracingPolicy
metadata:
  name: ometsuke-credential-theft
spec:
  options:
    - name: policy-mode
      value: monitor
    - name: disable-kprobe-multi
      value: "1"
  kprobes:
    - call: security_file_open
      syscall: false
      args:
        - index: 0
          type: file
      selectors:
        - matchArgs:
            - index: 0
              operator: Prefix
              values:
                - /etc/shadow
          matchActions:
            - action: Post
`

func TestAddBinaryAllowlistPrependsAndMergesFailClosedSelector(t *testing.T) {
	out, note, err := policyschema.AddBinaryAllowlist(samplePolicy, "/usr/sbin/sshd")
	if err != nil {
		t.Fatalf("first allowlist: %v", err)
	}
	if !strings.Contains(out, "action: NoPost") || !strings.Contains(out, "/usr/sbin/sshd") {
		t.Fatalf("unexpected allowlist output:\n%s", out)
	}
	if !strings.Contains(note, "/usr/sbin/sshd") {
		t.Fatalf("note missing binary: %q", note)
	}
	// Adding a second binary merges cleanly into the same leading NoPost allowlist selector.
	out2, _, err := policyschema.AddBinaryAllowlist(out, "/usr/bin/sudo")
	if err != nil {
		t.Fatalf("second allowlist: %v", err)
	}
	if strings.Count(out2, "action: NoPost") != 1 {
		t.Fatalf("expected merged NoPost selector, got:\n%s", out2)
	}
	if !strings.Contains(out2, "/usr/bin/sudo") || !strings.Contains(out2, "/usr/sbin/sshd") {
		t.Fatalf("missing merged binaries:\n%s", out2)
	}
}

func TestAddBinaryAllowlistRejectsRelativePath(t *testing.T) {
	if _, _, err := policyschema.AddBinaryAllowlist(samplePolicy, "sshd"); err == nil {
		t.Fatal("expected error for non-absolute binary path")
	}
}
