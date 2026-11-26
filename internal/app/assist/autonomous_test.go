package assist_test

import (
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/assist"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
)

func TestAutomaticAssessmentRequiresExactCitedConsentFromTheModel(t *testing.T) {
	for _, tc := range []struct {
		text string
		refs []int
		want bool
	}{
		{"MATCH", []int{1, 2, 3, 4}, true}, {"INSUFFICIENT", []int{1, 2, 3, 4}, false}, {"MATCH", []int{1, 2, 3}, false}, {"MATCH with a different policy", []int{1, 2, 3, 4}, false}, {"MATCH", []int{1, 1, 3, 4}, false},
	} {
		m := &reader{claims: []casework.Claim{{Text: tc.text, Refs: tc.refs}}}
		got, err := assist.AssessAutonomous(t.Context(), m)
		if err != nil || got.Approved != tc.want || m.brief.Evidence != 4 || m.brief.Operation != "autonomous_assessment" || strings.Contains(m.brief.Document, "/tmp/") {
			t.Fatalf("unexpected closed assessment for %q", tc.text)
		}
	}
}
