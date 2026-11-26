package casework_test

import (
	"errors"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"testing"
	"time"
)

func TestAuditFollowsTheDecision(t *testing.T) {
	at := time.Now().UTC()
	c := casework.Case{ID: 1, Graph: "screen", Revision: 2, Container: "a1b2c3", ContainerName: "web", Propose: decision.ProposeIsolate, State: casework.Waiting}
	r := c.Opened(at)
	if r.Subject != "1" || r.Detail != audit.CaseDetail("screen", 2) || r.Action != audit.ActCaseOpen || r.Actor != audit.Ometsuke() {
		t.Fatal(r)
	}
	seal, err := audit.NewSeal(audit.Operator("Ada"), at, audit.Rejected, "keep running", "")
	if err != nil {
		t.Fatal(err)
	}
	r, err = c.SealWith(seal)
	if err != nil || r.Subject != "web" || r.Detail != "Isolate web" || r.Verdict != audit.Rejected || c.State != casework.Sealed || c.Seal == nil {
		t.Fatal(r, c, err)
	}
	if _, err = c.SealWith(seal); !errors.Is(err, errs.ErrConflict) {
		t.Fatalf("second seal: %v", err)
	}
}

func TestMachineCannotSealAWaitingCase(t *testing.T) {
	c := casework.Case{State: casework.Waiting, Propose: "review"}
	_, err := c.SealWith(audit.Seal{At: time.Now(), By: audit.Ometsuke(), Verdict: audit.Machine, Source: audit.FromMachine, Reason: "machine"})
	if err == nil || c.State != casework.Waiting || c.Seal != nil {
		t.Fatalf("machine seal changed case: %+v, %v", c, err)
	}
}
