package e2e

import (
	"strings"
	"testing"
)

func TestScenarioDownloadRun(t *testing.T) {
	localDecisionEnv(t)
	judgeStub(t, .9)
	p := spawn(t, "-listen", testListenAddr, "-data", t.TempDir(), "-replay", "../testdata/recordings/scenario-download-run.jsonl")
	p.waitReady()
	p.count(129)
	r := p.waitingDecision()
	if r.Confidence != .9 || r.Action != "Isolate web-frontend" {
		t.Fatalf("unexpected outcome %q (%.2f)", r.Action, r.Confidence)
	}
	var detail casePage
	p.getJSON("/api/v1/decisions/"+r.ID, &detail)
	for _, row := range detail.Evidence {
		if strings.Contains(row.Text, "cp /usr/bin/bash /tmp/.x/kworkerd") {
			return
		}
	}
	t.Fatal("the case did not cite the reviewed copy event")
}
