package casework_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func TestExplanationChecksEveryCitation(t *testing.T) {
	claims := []casework.Claim{{Text: "An entry was recorded.", Refs: []int{1, 5}}, {Text: "The evidence says nothing about the user."}, {Text: "The process exited.", Refs: []int{2}}}
	at := time.Now()
	e, err := casework.NewExplanation("Recorded activity", claims, 5, "test", at)
	if err != nil {
		t.Fatal(err)
	}
	claims[0].Refs[0] = 9
	if n, total := e.Backed(); n != 2 || total != 3 || e.Claims[0].Refs[0] != 1 || e.Model != "test" || e.At != at {
		t.Fatalf("unexpected explanation: %+v", e)
	}
	for _, tc := range []struct {
		name, title string
		claims      []casework.Claim
	}{
		{"no claims", "T", nil}, {"too many", "T", make([]casework.Claim, 13)}, {"long title", strings.Repeat("字", 121), claims},
		{"long claim", "T", []casework.Claim{{Text: strings.Repeat("字", 601)}}},
		{"bad lower bound", "T", []casework.Claim{{Text: "one", Refs: []int{0}}}},
		{"bad upper bound", "T", []casework.Claim{{Text: "one", Refs: []int{6}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := casework.NewExplanation(tc.title, tc.claims, 5, "test", at)
			if !errors.Is(err, errs.ErrInvalid) {
				t.Fatalf("got %v", err)
			}
		})
	}
}
