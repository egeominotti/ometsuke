package compliance_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/compliance"
)

func TestEvaluateAndRenderComplianceReport(t *testing.T) {
	now := time.Date(2026, 11, 29, 22, 15, 0, 0, time.UTC)
	rep := compliance.Evaluate(now, compliance.EvidenceInput{
		HostName:         "ometsuke-lab",
		AuditChainValid:  true,
		AuditRows:        42,
		ActivePolicies:   8,
		HardeningScore:   84,
		FleetNodesTotal:  4,
		FleetNodesPQ:     4,
		FourEyesSealed:   2,
		AIAgentsObserved: 3,
		DFIRClean:        true,
		ZeroAutoEnforce:  true,
	})
	if rep.OverallScore != 100 || len(rep.Frameworks) != 5 {
		t.Fatalf("OverallScore=%d Frameworks=%d, want 100 and 5", rep.OverallScore, len(rep.Frameworks))
	}
	aiOnly := rep.Filter("eu-ai-act")
	if len(aiOnly.Frameworks) != 1 || len(aiOnly.Controls) != 2 {
		t.Fatalf("Filter(eu-ai-act) = %+v", aiOnly)
	}
	md := compliance.RenderMarkdown(aiOnly)
	if !strings.Contains(md, "EU AI Act") || !strings.Contains(md, "Art. 14") {
		t.Fatalf("markdown missing expected AI Act sections:\n%s", md)
	}
}
