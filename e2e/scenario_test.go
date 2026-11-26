package e2e

import (
	"strings"
	"testing"
)

func TestScenarioDownloadRun(t *testing.T) {
	localDecisionEnv(t)
	judgeStub(t, .9)
	addr := freeAddr(t)
	p := spawn(t, "-listen", addr, "-data", t.TempDir(), "-replay", "../testdata/recordings/scenario-download-run.jsonl")
	p.base = "http://" + addr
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
