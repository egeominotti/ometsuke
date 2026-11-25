package ledger_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestClassify(t *testing.T) {
	tests := []struct {
		name   string
		tags   []string
		action ledger.Action
		want   ledger.Severity
	}{
		{"critical tag beats sigkill", []string{"severity:critical", "network"}, ledger.ActionSigkill, ledger.SeverityCritical},
		{"sigkill alone", []string{}, ledger.ActionSigkill, ledger.SeverityHigh},
		{"override alone", []string{}, ledger.ActionOverride, ledger.SeverityHigh},
		{"signal alone", []string{}, ledger.ActionSignal, ledger.SeverityHigh},
		{"post alone", []string{}, ledger.ActionPost, ledger.SeverityLow},
		{"medium tag", []string{"severity:medium"}, ledger.ActionNone, ledger.SeverityMedium},
		{"highest tag wins", []string{"severity:low", "severity:high"}, ledger.ActionNone, ledger.SeverityHigh},
		{"unknown tag ignored", []string{"severity:bogus"}, ledger.ActionNone, ledger.SeverityLow},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ledger.Classify(tt.tags, tt.action); got != tt.want {
				t.Fatalf("Classify(%v, %q) = %v, want %v", tt.tags, tt.action, got, tt.want)
			}
		})
	}
}

func TestSeverityNames(t *testing.T) {
	all := ledger.AllSeverities()
	if len(all) != 4 || !slices.IsSorted(all) {
		t.Fatalf("AllSeverities = %v, want the four levels lowest first", all)
	}
	for _, s := range all {
		got, err := ledger.ParseSeverity(s.String())
		if err != nil || got != s {
			t.Fatalf("ParseSeverity(%q) = %v, %v; want %v", s.String(), got, err, s)
		}
	}
	if _, err := ledger.ParseSeverity("urgent"); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("ParseSeverity(urgent) error = %v, want ErrInvalid", err)
	}
}
