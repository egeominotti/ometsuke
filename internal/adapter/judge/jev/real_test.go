package jev_test

import (
	"cmp"
	"os"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/judge/jev"
	"github.com/egeominotti/ometsuke/internal/adapter/shared/systemone"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
)

// TestRealJudge asks the real service, spending a fraction of a cent of
// the maintainer's account, so it runs only when the maintainer asks:
// OMETSUKE_REAL_JUDGE=jev with TYPESAFE_API_KEY set. TYPESAFE_BASE_URL overrides the address and
// OMETSUKE_REAL_JUDGE_MODEL the model (jev-1.14.0 by default). The document is
// made up (porttest.JudgeDocument): no real event data leaves the host,
// and the key is never printed.
func TestRealJudge(t *testing.T) {
	if os.Getenv("OMETSUKE_REAL_JUDGE") != jev.Name {
		t.Skip("set OMETSUKE_REAL_JUDGE=jev and TYPESAFE_API_KEY to ask the real service")
	}
	key := os.Getenv("TYPESAFE_API_KEY")
	if key == "" {
		t.Fatal("OMETSUKE_REAL_JUDGE=jev needs TYPESAFE_API_KEY")
	}
	base := cmp.Or(os.Getenv("TYPESAFE_BASE_URL"), "https://api.typesafe.ai")
	model := cmp.Or(os.Getenv("OMETSUKE_REAL_JUDGE_MODEL"), "jev-1.14.0")
	porttest.RunJudgeContract(t, porttest.JudgeFixture{
		Name: jev.Name, KeyName: "TYPESAFE_API_KEY", Model: model,
		New: func(t *testing.T, c porttest.JudgeCase) (port.Judge, bool) {
			k := key
			switch c {
			case porttest.JudgeTooLong, porttest.JudgeOtherModel:
				return nil, false // not asked of a paid service, or not arranged
			case porttest.JudgeWrongKey:
				k = "ometsuke-a-wrong-key"
			}
			j, err := jev.New(base, "TYPESAFE_API_KEY", func() string { return k })
			if err != nil {
				t.Fatal(err)
			}
			return j, true
		},
	})
	// What the body held, for docs/research/decision-models.md.
	endpoint, err := systemone.Endpoint(base, "/v1/systemone")
	if err != nil {
		t.Fatal(err)
	}
	c := systemone.Client{URL: endpoint, Key: func() string { return key }, KeyName: "TYPESAFE_API_KEY"}
	ans, err := c.Ask(t.Context(), model, porttest.JudgeDocument(t), porttest.JudgeProposition)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("asked %s: answered as %q, probability %v, usage %+v", model, ans.Model, ans.Probability, ans.Usage)
}
