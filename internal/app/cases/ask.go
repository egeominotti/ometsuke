package cases

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// Ask keeps the screened question and only claims backed by valid evidence
// references. Invalid model output is discarded as a whole.
func (s *Service) Ask(ctx context.Context, id int, question string) ([]casework.Claim, error) {
	question = strings.TrimSpace(question)
	if question == "" || utf8.RuneCountInString(question) > 500 {
		return nil, errs.Invalid("The question is invalid", "Write a question of 1 to 500 characters.")
	}
	model := s.explainer()
	if model == nil {
		return nil, errs.NotConfigured("No language model is configured", "Configure a language model in Settings to ask a question.")
	}
	question = modelText(question, 500)
	b, err := s.brief(ctx, id)
	if err != nil {
		return nil, err
	}
	b.Operation = "case-question"
	x, err := s.answer(ctx, model, b, question)
	if err != nil {
		return nil, err
	}
	if err := s.uow.Do(ctx, func(r port.Repos) error {
		return r.Explanations().AddAnswer(ctx, id, question, x.Claims, x.At)
	}); err != nil {
		return nil, err
	}
	return x.Claims, nil
}

// AnswerBrief answers an operator's question about numbered facts assembled by
// another application use case. It bills the active model and stores no answer.
func (s *Service) AnswerBrief(ctx context.Context, brief port.Brief, question string) (casework.Explanation, error) {
	model := s.explainer()
	if model == nil {
		return casework.Explanation{}, errs.NotConfigured("No language model is configured", "Configure a language model in Settings to ask a question.")
	}
	return s.answer(ctx, model, caseBrief{Brief: brief}, modelText(question, 500))
}

func (s *Service) answer(ctx context.Context, model port.Explainer, b caseBrief, question string) (casework.Explanation, error) {
	name := model.Model()
	key := budget.CallKey{Protocol: model.Protocol(), Model: port.UsageModel(model, name), Operation: b.Operation}
	price := s.o.Prices.ModelForUsage(name, key.Model)
	settle, err := s.reserve(ctx, b.Brief, question, price)
	if err != nil {
		return casework.Explanation{}, err
	}
	call, cancel := context.WithTimeout(ctx, modelDeadline)
	defer cancel()
	call, done := s.o.Meter.StartCall(call, key, price)
	claims, usage, err := model.Answer(call, b.Brief, question)
	settle(usage)
	defer func() { done(usage, err) }()
	if errors.Is(err, port.ErrDeclined) {
		return casework.Explanation{}, errors.Join(errs.Unavailable("The model declined to answer", "You can still inspect the original evidence."), port.ErrDeclined)
	}
	if err != nil {
		return casework.Explanation{}, err
	}
	x, err := s.validated("Answer", claims, b, key.Model)
	if err != nil {
		return casework.Explanation{}, errors.Join(errs.Unavailable("The model did not give a usable answer", "Its references must be drawn from the supplied evidence."), port.ErrInvalidResponse)
	}
	if b.ValidateAnswer != nil {
		if err = b.ValidateAnswer(x.Claims); err != nil {
			err = errors.Join(port.ErrInvalidResponse, err)
			return casework.Explanation{}, err
		}
	}
	return x, nil
}
