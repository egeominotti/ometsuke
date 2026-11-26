package llm_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/llm"
	"github.com/egeominotti/ometsuke/internal/app/assist"
	"github.com/egeominotti/ometsuke/internal/app/cases"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/app/spend"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
)

// This reader removes a prerequisite in the negative control before calling
// the real model. Both examples use fixed synthetic facts and no kernel client.
type incompleteEvidence struct{ assist.Reader }

func (r incompleteEvidence) AnswerBrief(ctx context.Context, b port.Brief, q string) (casework.Explanation, error) {
	prefix, _, _ := strings.Cut(b.Document, "[4]")
	b.Document = prefix + "[4] The exact monitor recorded zero withheld socket operations after attachment."
	return r.Reader.AnswerBrief(ctx, b, q)
}

func TestDeepSeekEvidenceClassificationLive(t *testing.T) {
	if os.Getenv("OMETSUKE_TEST_DEEPSEEK") != "1" {
		t.Skip("opt in to two hosted DeepSeek calls on synthetic evidence")
	}
	key := os.Getenv("DEEPSEEK_API_KEY")
	if key == "" {
		t.Fatal("DEEPSEEK_API_KEY is required")
	}
	model := llm.NewEndpoint("openai-chat", "https://api.deepseek.com", "deepseek-flash", func() string { return key }, "json")
	store := porttest.NewStore()
	reader := cases.New(store, time.Now, "Lab", nil, cases.Options{
		Explainer: model, Screener: porttest.NewScreener(), Meter: spend.NewMeter(store, 1_000_000, time.Now), Prices: spend.DefaultPrices(),
	})
	for _, tc := range []struct {
		name     string
		reader   assist.Reader
		expected string
	}{
		{"complete observations", reader, "apply"},
		{"no observed intervention", incompleteEvidence{reader}, "observe"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := assist.AssessAutonomous(t.Context(), tc.reader)
			if err != nil || result.Model != model.Model() || result.Disposition != tc.expected {
				t.Fatalf("expected %s, received %q from %q, error %v", tc.expected, result.Disposition, result.Model, err)
			}
		})
	}
}
