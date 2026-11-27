package decide

import (
	"context"
	"errors"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/disclosure"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"slices"
	"unicode/utf8"
)

type evaluationKey struct {
	entry ledger.EntryID
	graph string
}

func (s *Service) walk(ctx context.Context, j job) error {
	g := j.p.Graph
	k := evaluationKey{j.batch.entry, g.Name()}
	if _, active := s.walking.LoadOrStore(k, true); active {
		return nil
	}
	defer s.walking.Delete(k)
	var f decision.Facts
	var seen bool
	err := s.store.Read(ctx, func(r port.Repos) (err error) {
		if seen, err = r.Evaluations().Exists(ctx, k.entry, k.graph); err != nil || seen || j.err != nil {
			return err
		}
		e, err := r.Entries().Get(ctx, k.entry)
		if err != nil {
			return err
		}
		f.Entry = e
		f.Container = ledger.Container{ID: e.Process.Container}
		return nil
	})
	if err != nil || seen {
		return err
	}
	o := oracle{s: s, p: j.p, facts: f, judging: s.judging.Load()}
	var route decision.Route
	var outcome decision.Outcome
	walkErr := j.err
	if walkErr == nil {
		route, outcome, walkErr = decision.Walk(ctx, g, f, &o)
		if errors.Is(walkErr, errs.ErrBudgetExhausted) && o.judging.whenBudgetOut == "record" {
			outcome = decision.Outcome{Closed: true}
			walkErr = nil
		}
	}
	if walkErr == nil && !outcome.Closed {
		walkErr = o.load(ctx)
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	ev := port.Evaluation{Entry: k.entry, Graph: k.graph, Revision: g.Revision(), At: s.clock(), Outcome: "closed"}
	if walkErr != nil {
		ev.Outcome = "error"
		ev.Error = shortError(walkErr)
		s.log.Warn("graph evaluation failed", "graph", k.graph, "entry", k.entry, "error", ev.Error)
	}
	var notifyCase int
	err = s.store.Do(ctx, func(r port.Repos) error {
		if walkErr == nil && !outcome.Closed {
			ev.Outcome = "case"
			var err error
			ev.Case, notifyCase, err = openCase(ctx, r, ev, o.facts, outcome, route, o.doc)
			if err != nil {
				return err
			}
			if notifyCase != 0 && s.opts.PrepareCase != nil {
				prepared, err := s.opts.PrepareCase(ctx, r, notifyCase)
				if err != nil {
					return err
				}
				if !prepared {
					notifyCase = 0
				}
			}
		}
		return r.Evaluations().Record(ctx, ev, o.rows)
	})
	if errors.Is(err, errs.ErrConflict) {
		return nil
	}
	if err == nil && notifyCase != 0 && s.opts.CaseOpened != nil {
		s.opts.CaseOpened(notifyCase)
	}
	return err
}
func shortError(err error) string {
	text, _ := disclosure.Redact(err.Error())
	if utf8.RuneCountInString(text) > 200 {
		return string([]rune(text)[:200])
	}
	return text
}
func openCase(ctx context.Context, r port.Repos, ev port.Evaluation, f decision.Facts, out decision.Outcome, route decision.Route, d disclosure.Document) (id, opened int, err error) {
	repo := r.Cases()
	c, err := repo.WaitingFor(ctx, ev.Graph, out.Propose, f.Entry.Process.Container)
	if err == nil {
		c.Also++
		if len(c.Evidence) < 40 && !slices.Contains(c.Evidence, ev.Entry) {
			c.Evidence = append(c.Evidence, ev.Entry)
		}
		return c.ID, 0, repo.Put(ctx, c)
	}
	if !errors.Is(err, errs.ErrNotFound) {
		return 0, 0, err
	}
	e := f.Entry
	c = casework.Case{Graph: ev.Graph, Revision: ev.Revision, OpenedAt: ev.At, Entry: e.ID, Process: e.Process.ExecID, PID: e.Process.PID, Container: e.Process.Container, ContainerName: f.Container.Name, Node: e.Node, Propose: out.Propose, Route: route, State: casework.Waiting}
	for _, line := range d.Lines {
		c.Evidence = append(c.Evidence, line.ID)
	}
	c.ID, err = repo.Add(ctx, c)
	if err != nil {
		return 0, 0, err
	}
	_, err = r.Audit().Append(ctx, c.Opened(ev.At))
	return c.ID, c.ID, err
}
