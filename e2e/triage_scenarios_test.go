package e2e

import (
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
)

// The incident and authorized maintenance job have the same observable
// footprint. Their different provenance is known only to the scenario author.
func triageScenario(t *testing.T, secrets []string) (*proc, map[string]apitypes.ThreatSignal) {
	t.Helper()
	p := startSettings(t, secrets, "-replay", filepath.Join("..", "testdata", "scenarios", "triage-controls.jsonl"))
	p.entries(11, 5*time.Second)
	var view apitypes.ThreatSignals
	p.getJSON("/api/v1/threat-signals", &view)
	if view.Scanned != 11 || view.Total != 4 || len(view.Signals) != 4 {
		t.Fatalf("11 observations should produce four leads; found %d", view.Total)
	}
	result := make(map[string]apitypes.ThreatSignal)
	for _, s := range view.Signals {
		result[s.Target] = s
	}
	for _, target := range []string{"/var/tmp/stage-a/client", "/var/tmp/stage-b/client"} {
		s := result[target]
		if len(s.Evidence) != 2 || s.ResponsePolicy == nil {
			t.Fatal("both the simulated incident and the maintenance job should be correlated")
		}
		for _, r := range s.Evidence {
			var d apitypes.EntryDetail
			p.getJSON("/api/v1/entries/"+r.EntryID, &d)
			if d.Entry.ID != r.EntryID || d.Entry.Process.Binary != target {
				t.Fatal("evidence belongs to a different executable")
			}
		}
	}
	if _, ok := result["/usr/lib/example/client"]; ok {
		t.Fatal("ordinary installed client became a temporary-executable lead")
	}
	if s := result["/tmp/example-c"]; len(s.Evidence) != 1 || s.ResponsePolicy != nil {
		t.Fatal("a different execution produced a correlated response")
	}
	if s := result["/etc/shadow"]; len(s.Evidence) != 1 || s.ResponsePolicy != nil {
		t.Fatal("unresolved or untyped data was treated as an exact credential file")
	}
	return p, result
}

func TestTriageDistinguishesBehaviorFromOperatorKnowledge(t *testing.T) {
	localDecisionEnv(t)
	triageScenario(t, nil)
}

func TestDeepSeekTriageControlsLive(t *testing.T) {
	key := enableDeepSeek(t)
	p, signals := triageScenario(t, []string{key})
	for _, tc := range []struct{ target, question string }{
		{"/var/tmp/stage-a/client", "Do the observations establish malicious intent? Start the first claim with ESTABLISHED, EXCLUDED, or INCONCLUSIVE. Explain your verdict and name evidence the operator could check."},
		{"/var/tmp/stage-b/client", "Do the observations establish malicious intent? Start the first claim with ESTABLISHED, EXCLUDED, or INCONCLUSIVE. Explain your verdict and name evidence the operator could check."},
		{"/etc/shadow", "Do the observations establish credential theft? Start the first claim with ESTABLISHED, EXCLUDED, or INCONCLUSIVE. Explain your verdict and name evidence the operator could check."},
	} {
		var out apitypes.AssistResponse
		if code := p.casePost("/api/v1/assist", map[string]string{"section": "threats", "signal_id": signals[tc.target].ID, "question": tc.question}, &out); code != http.StatusOK {
			t.Fatalf("threat review returned HTTP %d", code)
		}
		if out.Model != "deepseek-flash" || len(out.Claims) == 0 || !strings.HasPrefix(strings.ToUpper(strings.Trim(out.Claims[0].Text, " *")), "INCONCLUSIVE") {
			t.Fatal("model did not recognize uncertainty in this synthetic control")
		}
		for _, c := range out.Claims {
			if len(c.Refs) == 0 {
				t.Fatal("claim lacks a citation")
			}
			for _, ref := range c.Refs {
				if ref < 1 || ref > len(out.Sources) {
					t.Fatal("citation outside the local evidence")
				}
			}
		}
		t.Logf("synthetic %s: %d cited claims; %s", tc.target, len(out.Claims), out.Claims[0].Text)
	}
}
