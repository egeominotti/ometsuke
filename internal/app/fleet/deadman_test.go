package fleet_test

import (
	"slices"
	"testing"
	"time"

	appfleet "github.com/egeominotti/ometsuke/internal/app/fleet"
)

func TestDeadManSwitchRevertsUnconfirmedEnforceOnHeartbeatLoss(t *testing.T) {
	now := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	dm := appfleet.NewDeadManSwitch(60*time.Second, 3)

	dm.Arm("strict-egress-guard", 4, now)
	if got := dm.Pending(); !slices.Equal(got, []string{"strict-egress-guard"}) {
		t.Fatalf("pending = %v", got)
	}

	// 2 failures within grace window do not revert yet.
	if rev := dm.HeartbeatFailed(now.Add(15 * time.Second)); len(rev) != 0 {
		t.Fatalf("unexpected early revert: %v", rev)
	}
	if rev := dm.HeartbeatFailed(now.Add(30 * time.Second)); len(rev) != 0 {
		t.Fatalf("unexpected early revert: %v", rev)
	}

	// 3rd consecutive failure triggers automatic rollback to monitor!
	rev := dm.HeartbeatFailed(now.Add(45 * time.Second))
	if !slices.Equal(rev, []string{"strict-egress-guard"}) {
		t.Fatalf("revert = %v, want [strict-egress-guard]", rev)
	}
	// Policy stays armed until MarkRolledBack confirms Tetragon succeeded.
	if got := dm.Pending(); !slices.Equal(got, []string{"strict-egress-guard"}) {
		t.Fatalf("expected policy still pending before MarkRolledBack, got %v", got)
	}
	dm.MarkRolledBack("strict-egress-guard")
	if got := dm.Pending(); len(got) != 0 {
		t.Fatalf("expected empty pending after MarkRolledBack, got %v", got)
	}
	if !dm.IsTripped("strict-egress-guard", 4) {
		t.Fatal("expected revision 4 to be marked tripped after MarkRolledBack")
	}
}

func TestDeadManSwitchConfirmsAfterHealthyHeartbeats(t *testing.T) {
	now := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	dm := appfleet.NewDeadManSwitch(60*time.Second, 2)
	dm.Arm("cred-guard", 1, now)

	// Two consecutive healthy heartbeats confirm the enforce transition.
	dm.HeartbeatOK(now.Add(20 * time.Second))
	dm.HeartbeatOK(now.Add(40 * time.Second))
	if got := dm.Pending(); len(got) != 0 {
		t.Fatalf("expected policy confirmed, still pending: %v", got)
	}

	// Later transient hub outages do NOT roll back an already-confirmed policy.
	if rev := dm.HeartbeatFailed(now.Add(120 * time.Second)); len(rev) != 0 {
		t.Fatalf("confirmed policy should not revert: %v", rev)
	}
	if rev := dm.HeartbeatFailed(now.Add(140 * time.Second)); len(rev) != 0 {
		t.Fatalf("confirmed policy should not revert: %v", rev)
	}
}

func TestDeadManSwitchRetriesFailedRollbackAndLatchesTrippedRevision(t *testing.T) {
	now := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	dm := appfleet.NewDeadManSwitch(60*time.Second, 2)
	dm.Arm("egress-lock", 7, now)

	// First failure below threshold; second triggers rollback candidate.
	if rev := dm.HeartbeatFailed(now.Add(10 * time.Second)); len(rev) != 0 {
		t.Fatalf("unexpected early revert: %v", rev)
	}
	if rev := dm.HeartbeatFailed(now.Add(20 * time.Second)); !slices.Equal(rev, []string{"egress-lock"}) {
		t.Fatalf("revert #1 = %v, want [egress-lock]", rev)
	}

	// Simulated local SetPolicyMode(Watch) failure: MarkRolledBack NOT called.
	// Subsequent failure MUST retry rollback and NOT mark revision tripped yet.
	if dm.IsTripped("egress-lock", 7) {
		t.Fatal("policy must not be tripped before rollback succeeds")
	}
	if rev := dm.HeartbeatFailed(now.Add(30 * time.Second)); !slices.Equal(rev, []string{"egress-lock"}) {
		t.Fatalf("retry revert #2 = %v, want [egress-lock]", rev)
	}

	// Rollback finally succeeds -> latches revision 7 and stops retrying.
	dm.MarkRolledBack("egress-lock")
	if rev := dm.HeartbeatFailed(now.Add(40 * time.Second)); len(rev) != 0 {
		t.Fatalf("post-rollback revert = %v, want empty", rev)
	}
	if !dm.IsTripped("egress-lock", 7) {
		t.Fatal("expected revision 7 tripped")
	}
	if dm.IsTripped("egress-lock", 8) || dm.IsTripped("egress-lock", 0) {
		t.Fatal("newer or zero revision must not be tripped")
	}

	// Explicit Disarm clears tripped state.
	dm.Disarm("egress-lock")
	if dm.IsTripped("egress-lock", 7) {
		t.Fatal("Disarm must clear tripped revision")
	}

	// Arming a new human-sealed revision also supersedes an older tripped revision.
	dm.Arm("egress-lock", 7, now)
	_ = dm.HeartbeatFailed(now.Add(50 * time.Second))
	_ = dm.HeartbeatFailed(now.Add(60 * time.Second))
	dm.MarkRolledBack("egress-lock")
	dm.Arm("egress-lock", 8, now.Add(70*time.Second))
	if dm.IsTripped("egress-lock", 7) {
		t.Fatal("Arm with newer revision should clear prior tripped revision")
	}
}
