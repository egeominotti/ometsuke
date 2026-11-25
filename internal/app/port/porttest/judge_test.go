package porttest_test

import (
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
)

func TestJudgeFakeMeetsContract(t *testing.T) {
	porttest.RunJudgeContract(t, porttest.JudgeFixture{
		Name: "jev", KeyName: "TYPESAFE_API_KEY", Model: "jev-1.14.0",
		New: func(_ *testing.T, c porttest.JudgeCase) (port.Judge, bool) {
			j := porttest.NewJudge("jev", "TYPESAFE_API_KEY")
			j.SetProbability(func(string, string) float64 { return 0.94 })
			switch c {
			case porttest.JudgeWrongKey:
				j.RefuseKey()
			case porttest.JudgeOtherModel:
				j.AnswerAs("jev-1.13.0")
			}
			return j, true
		},
	})
}

func TestJudgeFakeOffersOnlyWhatItNames(t *testing.T) {
	j := porttest.NewJudge("jev", "TYPESAFE_API_KEY")
	j.Offer("jev-1.14.0")
	for model, want := range map[string]bool{"jev-1.14.0": true, "jev-1.13.0": false} {
		if got, err := j.Offers(t.Context(), model); err != nil || got != want {
			t.Errorf("Offers(%q) = %v, %v; want %v", model, got, err, want)
		}
	}
	if _, _, err := j.Judge(t.Context(), "jev-1.14.0", porttest.JudgeProposition, "doc"); err != nil {
		t.Fatal(err)
	}
	if calls := j.Calls(); len(calls) != 1 || calls[0].Document != "doc" {
		t.Errorf("Calls() = %+v", calls)
	}
}
