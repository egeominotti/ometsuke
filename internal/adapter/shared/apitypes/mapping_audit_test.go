package apitypes_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/audits"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
)

func TestTheAuditEnumsAreTheDomains(t *testing.T) {
	verdicts := []string{string(audit.Approved), string(audit.Rejected), string(audit.Machine)}
	sources := []string{string(audit.Written), string(audit.DraftAccepted), string(audit.DraftEdited), string(audit.FromMachine), string(audit.FromSettings)}
	for name, want := range map[string][]string{"AuditVerdict": verdicts, "ReasonSource": sources} {
		got := generated(t, name)
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s = %v, want the domain's %v", name, got, want)
		}
	}
}

func TestFromAuditRows(t *testing.T) {
	at := time.Date(2026, 11, 25, 15, 2, 11, 0, time.FixedZone("CET", 3600))
	got := apitypes.FromAuditRows([]audits.Row{{ID: 3, At: at, Verdict: "machine", What: "w", Target: "t", Reason: "r", By: "Ometsuke", Source: "machine"}})
	want := apitypes.AuditRow{ID: 3, At: at.UTC(), Verdict: apitypes.AuditVerdictMachine, What: "w", Target: "t", Reason: "r",
		By: "Ometsuke", ReasonSource: apitypes.ReasonSourceMachine}
	if len(got.Rows) != 1 || got.Rows[0] != want || got.Rows[0].At.Location() != time.UTC {
		t.Errorf("FromAuditRows = %+v, want %+v", got.Rows, want)
	}
	if empty := apitypes.FromAuditRows(nil); empty.Rows == nil {
		t.Error("an empty log maps to a nil list, which is sent as null")
	}
}
