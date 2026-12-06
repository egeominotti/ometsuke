package cases

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/words"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/disclosure"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

const modelDeadline = 90 * time.Second

type caseBrief struct {
	port.Brief
	caseNumbers []int
}

func (s *Service) brief(ctx context.Context, id int) (caseBrief, error) {
	if s.o.Screener == nil {
		return caseBrief{}, errs.Unavailable("The evidence screener is unavailable", "")
	}
	var c casework.Case
	var container ledger.Container
	var entries []ledger.Entry
	err := s.uow.Read(ctx, func(r port.Repos) (err error) {
		if c, err = r.Cases().Get(ctx, id); err != nil {
			return err
		}
		if container, err = readContainer(ctx, r, c.Container); err != nil {
			return err
		}
		for _, entry := range c.Evidence {
			e, err := r.Entries().Get(ctx, entry)
			if errors.Is(err, errs.ErrNotFound) {
				continue
			}
			if err != nil {
				return err
			}
			entries = append(entries, e)
		}
		if len(entries) == 0 && len(c.Evidence) > 0 {
			return errs.Conflict("Case evidence was pruned", "All ledger entries referenced by this case have been pruned by retention.")
		}
		return nil
	})
	if err != nil {
		return caseBrief{}, err
	}
	doc := disclosure.NewDocument(c.Node, container, entries, disclosure.Default, s.o.Screener.Screen)
	// The target name is event data and belongs only inside the screened document.
	b := caseBrief{Operation: "case-explanation", Proposal: words.ProposalHop(c.Propose), Document: doc.Text(), Evidence: len(doc.Lines)}
	for _, hop := range c.Route.Hops {
		b.Route = append(b.Route, modelText(hop.Step+": "+string(hop.Answer), 512))
	}
	number := make(map[ledger.EntryID]int, len(c.Evidence))
	for i, entry := range c.Evidence {
		if number[entry] == 0 {
			number[entry] = i + 1
		}
	}
	for _, line := range doc.Lines {
		b.caseNumbers = append(b.caseNumbers, number[line.ID])
	}
	return b, nil
}

func readContainer(ctx context.Context, r port.Repos, id ledger.ContainerID) (ledger.Container, error) {
	if id == "" {
		return ledger.Container{}, nil
	}
	c, err := r.Containers().Get(ctx, id)
	if errors.Is(err, errs.ErrNotFound) {
		return ledger.Container{ID: id}, nil
	}
	return c, err
}

func modelText(text string, limit int) string {
	text, _ = disclosure.Redact(text)
	chars := []rune(strings.TrimSpace(text))
	return string(chars[:min(len(chars), limit)])
}

func (s *Service) reserve(ctx context.Context, b port.Brief, question string, price budget.Price) (func(budget.Usage), error) {
	if s.o.Meter == nil {
		return nil, errs.Unavailable("Today's language model budget is unavailable", "")
	}
	chars := len(b.Document) + len(b.Proposal) + len(question)
	for _, hop := range b.Route {
		chars += len(hop) + 1
	}
	usage := budget.Estimate(chars)
	usage.OutputTokens = port.ModelMaxOutputTokens
	settle, err := s.o.Meter.Reserve(ctx, price.Cost(usage))
	if err != nil {
		return nil, err
	}
	return func(used budget.Usage) { settle(price.Cost(used)) }, nil
}

func (s *Service) validated(title string, claims []casework.Claim, b caseBrief, model string) (casework.Explanation, error) {
	x, err := casework.NewExplanation(title, claims, b.Evidence, model, s.clock())
	if err != nil {
		return x, err
	}
	x.Title = modelText(x.Title, 120)
	for i := range x.Claims {
		claim := &x.Claims[i]
		claim.Text = modelText(claim.Text, 600)
		if b.caseNumbers != nil {
			for j, n := range claim.Refs {
				claim.Refs[j] = b.caseNumbers[n-1]
			}
		}
	}
	return x, nil
}
