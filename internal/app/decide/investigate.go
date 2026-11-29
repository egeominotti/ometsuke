package decide

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

const investigationNoteMaxRunes = 240

// Investigate answers a KindInvestigated graph step (J-7) using the configured
// explainer LLM over the screened evidence document. Any missing model, budget
// exhaustion (when not set to record), or unusable response safely falls back
// to decision.Uncertain so the graph routes to human review rather than acting.
func (o *oracle) Investigate(ctx context.Context, step decision.Step, _ decision.Facts) (decision.Answer, string, error) {
	if err := o.load(ctx); err != nil {
		return decision.Uncertain, "", err
	}
	ex := o.s.explainer()
	if ex == nil {
		return decision.Uncertain, "No language model is configured for AI investigation.", nil
	}
	docText := o.doc.Text()
	price := o.s.prices.Model(ex.Model())
	est := budget.Estimate(len(docText))
	est.OutputTokens = port.ModelMaxOutputTokens
	settle, err := o.s.meter.Reserve(ctx, price.Cost(est))
	if err != nil {
		if errors.Is(err, errs.ErrBudgetExhausted) {
			if o.judging.whenBudgetOut == "record" {
				return decision.Uncertain, "", errs.ErrBudgetExhausted
			}
			return decision.Uncertain, "Daily model budget exhausted; taking uncertain branch.", nil
		}
		if ctx.Err() == nil {
			o.s.log.Warn("could not reserve model cost for investigation", "step", step.Name)
		}
		return decision.Uncertain, "Model cost reservation unavailable; taking uncertain branch.", nil
	}
	callCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	label := port.UsageModel(ex, ex.Model())
	callCtx, done := o.s.meter.StartCall(callCtx, budget.CallKey{Protocol: ex.Protocol(), Model: label, Operation: "investigation"}, price)
	brief := port.Brief{
		Operation: "investigation",
		Proposal:  "investigate step " + step.Name,
		Document:  docText,
		Evidence:  len(o.doc.Lines),
	}
	question := "Investigate the proposition: " + step.Proposition + ". Begin your first claim with YES:, NO:, or UNCERTAIN: followed by one concise sentence grounded in the cited entries."
	claims, usage, err := ex.Answer(callCtx, brief, question)
	settle(price.Cost(usage))
	done(usage, err)
	if err != nil || len(claims) == 0 {
		if ctx.Err() == nil {
			o.s.log.Warn("language model did not return a usable investigation verdict", "step", step.Name, "model", label)
		}
		return decision.Uncertain, "Language model did not return a usable investigation verdict.", nil
	}
	ans, summary := parseInvestigationClaims(claims)
	return ans, summary, nil
}

func parseInvestigationClaims(claims []casework.Claim) (decision.Answer, string) {
	first := strings.TrimSpace(claims[0].Text)
	upper := strings.ToUpper(first)
	ans := decision.Uncertain
	rest := first
	switch {
	case strings.HasPrefix(upper, "YES:") || strings.HasPrefix(upper, "YES "):
		ans = decision.Yes
		rest = strings.TrimSpace(first[4:])
	case strings.HasPrefix(upper, "NO:") || strings.HasPrefix(upper, "NO "):
		ans = decision.No
		rest = strings.TrimSpace(first[3:])
	case strings.HasPrefix(upper, "UNCERTAIN:") || strings.HasPrefix(upper, "UNCERTAIN "):
		ans = decision.Uncertain
		rest = strings.TrimSpace(first[10:])
	}
	if rest == "" {
		rest = first
	}
	if utf8.RuneCountInString(rest) > investigationNoteMaxRunes {
		rest = string([]rune(rest)[:investigationNoteMaxRunes])
	}
	return ans, rest
}
