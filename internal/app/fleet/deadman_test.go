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

	dm.Arm("strict-egress-guard", now)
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
	if got := dm.Pending(); len(got) != 0 {
		t.Fatalf("expected empty pending after rollback, got %v", got)
	}
}

func TestDeadManSwitchConfirmsAfterHealthyHeartbeats(t *testing.T) {
	now := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	dm := appfleet.NewDeadManSwitch(60*time.Second, 2)
	dm.Arm("cred-guard", now)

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
