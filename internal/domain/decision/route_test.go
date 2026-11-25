package decision_test

import (
	"math"
	"testing"

	"github.com/egeominotti/ometsuke/internal/domain/decision"
)

func readHop(a decision.Answer) decision.Hop {
	return decision.Hop{Step: "read", Kind: decision.KindRead, Answer: a}
}

func judgedHop(a decision.Answer, p float64) decision.Hop {
	return decision.Hop{
		Step: "judged", Kind: decision.KindJudged, Answer: a,
		Judgment: &decision.Judgment{Judged: true, Probability: p},
	}
}

func TestRouteConfidence(t *testing.T) {
	tests := []struct {
		name      string
		hops      []decision.Hop
		want      float64
		uncertain bool
	}{
		{"no hop", nil, 1, false},
		{"no judged hop", []decision.Hop{readHop(decision.No), readHop(decision.Yes)}, 1, false},
		{"yes at 0.94", []decision.Hop{readHop(decision.No), judgedHop(decision.Yes, 0.94)}, 0.94, false},
		{"yes at 0.9 then no at 0.2", []decision.Hop{judgedHop(decision.Yes, 0.9), judgedHop(decision.No, 0.2)}, 0.72, false},
		{"uncertain at 0.52", []decision.Hop{judgedHop(decision.Uncertain, 0.52)}, 0.52, true},
		{"not judged leaves no confidence", []decision.Hop{
			judgedHop(decision.Yes, 0.9),
			{Step: "judged", Kind: decision.KindJudged, Answer: decision.Uncertain, Judgment: &decision.Judgment{Why: "no-judge", Probability: 0.99}},
		}, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := decision.Route{Hops: tt.hops}
			if got := r.Confidence(); math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("Confidence() = %v, want %v", got, tt.want)
			}
			if got := r.Uncertain(); got != tt.uncertain {
				t.Errorf("Uncertain() = %v, want %v", got, tt.uncertain)
			}
		})
	}
}
