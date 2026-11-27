package egresskernel

import (
	"os"
	"testing"
	"time"

	"github.com/cilium/ebpf"
)

// Exercises the kernel clock acknowledgement without attaching any program
// or creating an egress policy. The only affected object is a private array.
func TestLabConfirmationUsesKernelClock(t *testing.T) {
	if os.Getenv("OMETSUKE_LAB_EGRESS_OBSERVE") != "1" {
		t.Skip("requires BPF capability")
	}
	m, err := ebpf.NewMap(approvalSpec())
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	now, err := clockNow()
	if err != nil {
		t.Fatal(err)
	}
	future := now.boot + uint64(time.Second)
	if err := acknowledge(m, future); err != nil {
		t.Fatalf("timely: %v", err)
	}
	if err := acknowledge(m, now.boot); err == nil {
		t.Fatal("approved an expired trial")
	}
	var ack uint64
	if err := m.Lookup(uint32(0), &ack); err != nil || ack != future {
		t.Fatalf("ack=%d %v", ack, err)
	}
}
