package bench

import (
	"strings"
	"testing"
	"time"
)

func TestEvaluateDefaultCorpus(t *testing.T) {
	corpus := DefaultCorpus()
	rep := Evaluate(corpus, 0.85, time.Date(2026, 11, 29, 4, 0, 0, 0, time.UTC))
	if len(rep.Strategies) != 3 {
		t.Fatalf("expected 3 strategies, got %d", len(rep.Strategies))
	}
	graphJudge := rep.Strategies[1]
	if graphJudge.Precision < 0.99 || graphJudge.Recall < 0.99 {
		t.Fatalf("expected high precision/recall for graph+judge: %+v", graphJudge)
	}
	if graphJudge.NoiseReductionPct < 95 {
		t.Fatalf("expected >=95%% noise reduction, got %.1f%%", graphJudge.NoiseReductionPct)
	}
	if graphJudge.CostPer1kUSD >= rep.Strategies[2].CostPer1kUSD {
		t.Fatalf("expected graph+judge cost (%.4f) < llm-only cost (%.4f)", graphJudge.CostPer1kUSD, rep.Strategies[2].CostPer1kUSD)
	}
	md := rep.Markdown()
	if !strings.Contains(md, "decision-graph+judge") || !strings.Contains(md, "static-rules") {
		t.Fatalf("unexpected markdown:\n%s", md)
	}
}
