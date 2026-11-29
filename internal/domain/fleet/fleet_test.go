package fleet

import (
	"testing"
	"time"
)

func TestValidateNodeID(t *testing.T) {
	for _, good := range []NodeID{"node-1", "k8s.worker_02", "prod-eu-1a"} {
		if err := ValidateNodeID(good); err != nil {
			t.Errorf("ValidateNodeID(%q) unexpected error: %v", good, err)
		}
	}
	for _, bad := range []NodeID{"", "../etc", "has space", "-starts-with-dash"} {
		if err := ValidateNodeID(bad); err == nil {
			t.Errorf("ValidateNodeID(%q) expected error", bad)
		}
	}
}

func TestComputeStatus(t *testing.T) {
	now := time.Date(2026, 11, 29, 4, 0, 0, 0, time.UTC)
	if got := ComputeStatus(now.Add(-10*time.Second), now, 0); got != StatusOnline {
		t.Fatalf("got %q, want online", got)
	}
	if got := ComputeStatus(now.Add(-10*time.Second), now, 3); got != StatusDegraded {
		t.Fatalf("got %q, want degraded", got)
	}
	if got := ComputeStatus(now.Add(-2*time.Minute), now, 0); got != StatusOffline {
		t.Fatalf("got %q, want offline", got)
	}
}

func TestDesiredPolicyCheck(t *testing.T) {
	p := DesiredPolicy{
		Name:     "watch-shadow",
		YAML:     "apiVersion: cilium.io/v1alpha1\nkind: TracingPolicy",
		Mode:     "monitor",
		SealedBy: "alice@acme.io",
		Reason:   "monitor credential access across cluster",
	}
	if err := p.Check(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	unsealed := p
	unsealed.Reason = ""
	if err := unsealed.Check(); err == nil {
		t.Fatal("expected seal error when reason is empty")
	}
}
