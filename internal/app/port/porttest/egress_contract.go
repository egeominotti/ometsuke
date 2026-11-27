package porttest

import (
	"slices"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
)

func RunEgressTargetsContract(t *testing.T, targets port.EgressTargets, key string) {
	t.Helper()
	list, err := targets.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	want, err := targets.Resolve(t.Context(), key)
	if err != nil {
		t.Fatal(err)
	}
	if want.Key != key || want.Generation == "" || want.Cgroup == "" || want.Inode == 0 || !slices.Contains(list, want) {
		t.Fatalf("target %v not identified in %v", want, list)
	}
	if _, err := targets.Resolve(t.Context(), "/"); err == nil {
		t.Fatal("accepted broad target")
	}
}

// RunEgressKernelContract must be given a fresh isolated cgroup. It leaves both hooks observing.
func RunEgressKernelContract(t *testing.T, kernel port.EgressKernel, target egress.Target) {
	t.Helper()
	ctx := t.Context()
	s, err := kernel.Status(ctx, target)
	if err != nil || s.Mode != "inactive" || s.IPv4 || s.IPv6 {
		t.Fatalf("initial: %v, %v", s, err)
	}
	s, err = kernel.Apply(ctx, target, egress.Command{Action: "observe"})
	if err != nil || s.Mode != "observe" || !s.IPv4 || !s.IPv6 {
		t.Fatalf("observe: %v, %v", s, err)
	}
	if got, err := kernel.Status(ctx, target); err != nil || got != s {
		t.Fatalf("readback: %v %v", got, err)
	}
	if _, _, err := kernel.Drain(ctx, target); err != nil {
		t.Fatal(err)
	}
}
