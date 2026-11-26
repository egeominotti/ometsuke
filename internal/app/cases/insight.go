package cases

import (
	"context"
	"errors"
	"fmt"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/disclosure"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type Insight struct {
	Title  string
	Claims []casework.Claim
	Case   int
}

const insightEntries = 10

// EntryInsight reads a linked case or a completed explanation. A new
// request for a serious entry may use the single background insight worker.
func (s *Service) EntryInsight(ctx context.Context, id ledger.EntryID) (Insight, error) {
	var result Insight
	var schedule bool
	err := s.uow.Read(ctx, func(r port.Repos) error {
		c, err := r.Cases().WithEvidence(ctx, id)
		if err == nil {
			result.Case, result.Title = c.ID, fallbackTitle(c)
			state, x, err := r.Explanations().Case(ctx, c.ID)
			if err == nil && state == stateReady {
				result.Title, result.Claims = x.Title, firstClaims(x.Claims)
			}
			return ignoreMissing(err)
		}
		if !errors.Is(err, errs.ErrNotFound) {
			return ignoreMissing(err)
		}
		e, err := r.Entries().Get(ctx, id)
		if err != nil || e.Severity < ledger.SeverityHigh {
			return ignoreMissing(err)
		}
		x, err := r.Explanations().Entry(ctx, id)
		if err == nil {
			result.Title, result.Claims = x.Title, firstClaims(x.Claims)
		} else {
			schedule = errors.Is(err, errs.ErrNotFound)
		}
		return ignoreMissing(err)
	})
	if err != nil {
		if ctx.Err() == nil {
			s.log.Warn("could not read entry insight", "entry", id)
		}
		return Insight{}, nil
	}
	if schedule && s.explainer() != nil && s.o.Screener != nil {
		s.startInsight(id)
	}
	return result, nil
}

func firstClaims(claims []casework.Claim) []casework.Claim { return claims[:min(2, len(claims))] }

func ignoreMissing(err error) error {
	if errors.Is(err, errs.ErrNotFound) {
		return nil
	}
	return err
}

func (s *Service) startInsight(id ledger.EntryID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.insightBusy {
		s.insightBusy = true
		s.insight <- id
	}
}

func (s *Service) insightWorker(ctx context.Context) {
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return
		case id := <-s.insight:
			err := s.makeInsight(ctx, id)
			if err != nil && ctx.Err() == nil && !errors.Is(err, port.ErrDeclined) && !errors.Is(err, errs.ErrBudgetExhausted) {
				s.log.Warn("could not write entry insight", "entry", id)
			}
			s.mu.Lock()
			s.insightBusy = false
			s.mu.Unlock()
		}
	}
}

func (s *Service) makeInsight(ctx context.Context, id ledger.EntryID) error {
	model := s.explainer()
	if model == nil {
		return nil
	}
	var e ledger.Entry
	var c ledger.Container
	var entries []ledger.Entry
	err := s.uow.Read(ctx, func(r port.Repos) (err error) {
		if _, err := r.Cases().WithEvidence(ctx, id); !errors.Is(err, errs.ErrNotFound) {
			return err
		}
		if _, err := r.Explanations().Entry(ctx, id); !errors.Is(err, errs.ErrNotFound) {
			return err
		}
		if e, err = r.Entries().Get(ctx, id); err != nil {
			return err
		}
		if c, err = readContainer(ctx, r, e.Process.Container); err != nil {
			return err
		}
		entries = append(entries, e)
		if e.Process.ExecID == "" {
			return nil
		}
		page, err := r.Entries().List(ctx, ledger.Query{Process: e.Process.ExecID, Limit: insightEntries})
		if err != nil {
			return err
		}
		for _, peer := range page.Entries {
			if peer.ID != id && len(entries) < insightEntries {
				entries = append(entries, peer)
			}
		}
		return nil
	})
	if err != nil || len(entries) == 0 {
		return err
	}
	doc := disclosure.NewDocument(e.Node, c, entries, disclosure.Limits{Entries: insightEntries}, s.o.Screener.Screen)
	b := caseBrief{Operation: "entry-insight", Proposal: "Explain this recorded activity.", Document: doc.Text(), Evidence: len(doc.Lines)}
	x, _, err := s.generate(ctx, b, model)
	if err != nil {
		return err
	}
	return s.uow.Do(ctx, func(r port.Repos) error { return r.Explanations().PutEntry(ctx, id, x) })
}

// ProcessInsight picks the newest case that actually cites an entry of x.
func (s *Service) ProcessInsight(ctx context.Context, x ledger.ExecID) (Insight, error) {
	if x == "" {
		return Insight{}, nil
	}
	var newest casework.Case
	err := s.uow.Read(ctx, func(r port.Repos) error {
		q := ledger.Query{Process: x, Limit: ledger.MaxLimit}
		for {
			p, err := r.Entries().List(ctx, q)
			if err != nil {
				return err
			}
			for _, e := range p.Entries {
				c, err := r.Cases().WithEvidence(ctx, e.ID)
				if errors.Is(err, errs.ErrNotFound) {
					continue
				}
				if err != nil {
					return err
				}
				// WithEvidence uses this same order within a single entry.
				if c.OpenedAt.After(newest.OpenedAt) || (c.OpenedAt.Equal(newest.OpenedAt) && c.ID > newest.ID) {
					newest = c
				}
			}
			if p.Next == nil {
				return nil
			}
			q.Before = p.Next
		}
	})
	if err != nil {
		if ctx.Err() == nil {
			s.log.Warn("could not read process insight", "process", x)
		}
		return Insight{}, nil
	}
	if newest.ID == 0 {
		return Insight{}, nil
	}
	return Insight{Title: fmt.Sprintf("case %04d", newest.ID), Case: newest.ID}, nil
}
