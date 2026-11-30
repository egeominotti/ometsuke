package action_test

import (
	"math"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/action"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestActionCheckRejectsPIDOverflowAndUntrimmedContainer(t *testing.T) {
	sl, err := audit.NewSeal(audit.Operator("alice@acme.io"), time.Now().UTC(), audit.Approved, "verified incident", "")
	if err != nil {
		t.Fatal(err)
	}

	for _, badPID := range []uint32{0, 1, math.MaxInt32 + 1, math.MaxUint32} {
		for _, kind := range []action.Kind{action.KindKillProcess, action.KindFreezeProcess} {
			req := action.Request{Kind: kind, PID: badPID, Seal: sl}
			if err := req.Check(); err == nil {
				t.Errorf("Check(%s, pid=%d) = nil, want error", kind, badPID)
			}
		}
	}

	if err := (action.Request{Kind: action.KindFreezeProcess, PID: 4242, Seal: sl}).Check(); err != nil {
		t.Fatalf("valid PID rejected: %v", err)
	}

	if err := (action.Request{Kind: action.KindPauseContainer, ContainerID: ledger.ContainerID(" abcdef123456 "), Seal: sl}).Check(); err == nil {
		t.Fatal("untrimmed container ID should be rejected")
	}
	if err := (action.Request{Kind: action.KindPauseContainer, ContainerID: ledger.ContainerID("abcdef123456"), Seal: sl}).Check(); err != nil {
		t.Fatalf("valid container ID rejected: %v", err)
	}
}
