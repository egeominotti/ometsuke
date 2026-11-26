package cases

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/egeominotti/ometsuke/internal/app/port"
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
	if s.o.Explainer == nil {
		return nil, errs.NotConfigured("No language model is configured", "Configure the language model in the environment or the file named by -config, then start Ometsuke again. Settings shows the selected protocol and key source.")
	}
	question = modelText(question, 500)
	b, err := s.brief(ctx, id)
	if err != nil {
		return nil, err
	}
	settle, err := s.reserve(ctx, b.Brief, question)
	if err != nil {
		return nil, err
	}
	call, cancel := context.WithTimeout(ctx, modelDeadline)
	defer cancel()
	claims, usage, err := s.o.Explainer.Answer(call, b.Brief, question)
	settle(usage)
	if errors.Is(err, port.ErrDeclined) {
		return nil, errs.Unavailable("The model declined to answer", "The route and entries remain available.")
	}
	if err != nil {
		return nil, err
	}
	x, err := s.validated("Answer", claims, b)
	if err != nil {
		return nil, errs.Unavailable("The model did not give a usable answer", "Its references must be drawn from the supplied evidence.")
	}
	if err := s.uow.Do(ctx, func(r port.Repos) error {
		return r.Explanations().AddAnswer(ctx, id, question, x.Claims, x.At)
	}); err != nil {
		return nil, err
	}
	return x.Claims, nil
}
