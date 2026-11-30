package policy_test

import (
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

func TestAnalyzeBlastRadiusRiskTiers(t *testing.T) {
	now := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)

	empty := policy.AnalyzeBlastRadius(now, "shadow-write-guard", 168, nil)
	if empty.RiskLevel != "low" || empty.TotalMatches != 0 {
		t.Fatalf("empty blast radius = %+v", empty)
	}

	obs := []policy.BlastObservation{
		{At: now.Add(-10 * time.Minute), Node: "prod-01", Policy: "shadow-write-guard", Binary: "/usr/sbin/sshd", PID: 1, Container: "host"},
		{At: now.Add(-200 * time.Hour), Node: "prod-01", Policy: "shadow-write-guard", Binary: "/usr/bin/python3", PID: 42},
		{At: now.Add(-5 * time.Minute), Node: "prod-02", Policy: "other-policy", Binary: "/usr/bin/curl", PID: 99},
	}

	rep := policy.AnalyzeBlastRadius(now, "shadow-write-guard", 168, obs)
	if rep.RiskLevel != "critical" || rep.TotalMatches != 1 || len(rep.SystemBinariesHit) != 1 {
		t.Fatalf("critical blast radius = %+v", rep)
	}
	if rep.TopBinaries[0].Binary != "/usr/sbin/sshd" || !rep.TopBinaries[0].Critical {
		t.Fatalf("unexpected top binary: %+v", rep.TopBinaries)
	}
}
