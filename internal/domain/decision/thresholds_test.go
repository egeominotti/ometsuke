package decision_test

import (
	"errors"
	"math"
	"testing"

	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func TestNewThresholds(t *testing.T) {
	got, err := decision.NewThresholds(0.15, 0.85)
	if err != nil {
		t.Fatalf("NewThresholds(0.15, 0.85): %v", err)
	}
	if got.No != 0.15 || got.Yes != 0.85 {
		t.Errorf("NewThresholds(0.15, 0.85) = %+v", got)
	}
	for _, edge := range [][2]float64{{0, 1}, {0, 0.01}, {0.99, 1}} {
		if _, err := decision.NewThresholds(edge[0], edge[1]); err != nil {
			t.Errorf("NewThresholds(%v, %v): %v, want it held", edge[0], edge[1], err)
		}
	}
}

func TestNewThresholdsRefuses(t *testing.T) {
	nan := math.NaN()
	tests := []struct {
		name    string
		no, yes float64
	}{
		{"equal", 0.5, 0.5},
		{"crossed", 0.9, 0.1},
		{"no below zero", -0.1, 0.5},
		{"yes above one", 0.1, 1.1},
		{"no is NaN", nan, 0.5},
		{"yes is NaN", 0.1, nan},
		{"no is infinite", math.Inf(-1), 0.5},
		{"yes is infinite", 0.1, math.Inf(1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := decision.NewThresholds(tt.no, tt.yes)
			if !errors.Is(err, errs.ErrInvalid) {
				t.Errorf("NewThresholds(%v, %v) = %v, want ErrInvalid", tt.no, tt.yes, err)
			}
		})
	}
}

func TestVerdict(t *testing.T) {
	th, err := decision.NewThresholds(0.15, 0.85)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		p    float64
		want decision.Answer
	}{
		{0, decision.No},
		{0.15, decision.No},
		{0.1500001, decision.Uncertain},
		{0.5, decision.Uncertain},
		{0.8499, decision.Uncertain},
		{0.85, decision.Yes},
		{1, decision.Yes},
		{math.NaN(), decision.Uncertain},
	}
	for _, tt := range tests {
		if got := th.Verdict(tt.p); got != tt.want {
			t.Errorf("Verdict(%v) = %q, want %q", tt.p, got, tt.want)
		}
	}
}
