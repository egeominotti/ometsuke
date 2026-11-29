package cases

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/words"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// Desk joins stored cases to ledger evidence and the corresponding graph revision.
type Desk struct {
	*Service
	graphMu    sync.RWMutex
	graphs     map[string]decision.Graph
	configured atomic.Bool
}

func NewDesk(s *Service, graphs []decision.Graph, configured bool) *Desk {
	d := &Desk{Service: s, graphs: map[string]decision.Graph{}}
	d.SetConfigured(configured)
	for _, g := range graphs {
		d.graphs[g.Name()] = g
	}
	return d
}

// ReplaceGraph updates the graph definition held by the desk after a live edit.
func (d *Desk) ReplaceGraph(g decision.Graph) {
	d.graphMu.Lock()
	defer d.graphMu.Unlock()
	d.graphs[g.Name()] = g
}

// SetConfigured updates whether there is a judge or model to budget for.
func (d *Desk) SetConfigured(configured bool) { d.configured.Store(configured) }

func (d *Desk) definition(c casework.Case) decision.Graph {
	d.graphMu.RLock()
	g := d.graphs[c.Graph]
	d.graphMu.RUnlock()
	if g.Revision() != c.Revision {
		return decision.Graph{}
	}
	return g
}
func storedExplanation(ctx context.Context, r port.Repos, id int) (string, casework.Explanation, error) {
	state, x, err := r.Explanations().Case(ctx, id)
	if errors.Is(err, errs.ErrNotFound) {
		err = nil
	}
	return state, x, err
}
func waitingRow(ctx context.Context, r port.Repos, c casework.Case) (WaitingCase, error) {
	_, x, err := storedExplanation(ctx, r, c.ID)
	if err != nil {
		return WaitingCase{}, err
	}
	e, err := r.Entries().Get(ctx, c.Entry)
	if err != nil && !errors.Is(err, errs.ErrNotFound) {
		return WaitingCase{}, err
	}
	act, _ := c.Proposal()
	cmd, sev := command(e.Process), e.Severity.String()
	if errors.Is(err, errs.ErrNotFound) {
		cmd, sev = "(no longer in the ledger)", "low"
	}
	return WaitingCase{ID: caseID(c.ID), Label: "Case " + caseID(c.ID), To: caseTo(c.ID), At: c.OpenedAt, Severity: sev, Command: cmd, Title: cmp.Or(x.Title, fallbackTitle(c)), Action: act, Confidence: c.Route.Confidence(), Uncertain: c.Route.Uncertain()}, nil
}
func (d *Desk) List(ctx context.Context) (Decisions, error) {
	var v Decisions
	since := d.clock().Add(-7 * 24 * time.Hour)
	err := d.uow.Read(ctx, func(r port.Repos) error {
		waiting, err := r.Cases().Waiting(ctx, 0)
		if err != nil {
			return err
		}
		for _, c := range waiting {
			row, err := waitingRow(ctx, r, c)
			if err != nil {
				return err
			}
			v.Waiting = append(v.Waiting, row)
		}
		sealed, err := r.Cases().Sealed(ctx, since)
		if err != nil {
			return err
		}
		for _, c := range sealed {
			_, x, err := storedExplanation(ctx, r, c.ID)
			if err != nil {
				return err
			}
			action := "Nothing done"
			if c.Seal.Verdict == audit.Approved {
				proposal, _ := c.Proposal()
				action = "Approved: " + proposal
			}
			v.Sealed = append(v.Sealed, SealedCase{ID: caseID(c.ID), Verdict: c.Seal.Verdict, At: c.Seal.At, Title: cmp.Or(x.Title, fallbackTitle(c)), Reason: c.Seal.Reason, Action: action, By: c.Seal.By.Name})
		}
		reached, closed, person, dropped, err := r.Evaluations().Counts(ctx, since)
		v.Summary = summary(len(waiting), reached, closed, person, dropped)
		return err
	})
	return v, err
}
func (d *Desk) Overview(ctx context.Context) (Overview, error) {
	var v Overview
	err := d.uow.Read(ctx, func(r port.Repos) error {
		count, err := r.Cases().WaitingCount(ctx)
		if err != nil {
			return err
		}
		v.Clause = waitingClause(count)
		if count == 0 {
			return nil
		}
		cs, err := r.Cases().Waiting(ctx, 2)
		if err != nil {
			return err
		}
		for i, c := range cs {
			row, err := waitingRow(ctx, r, c)
			if err != nil {
				return err
			}
			item := OverviewCase{ID: row.ID, To: row.To, At: row.At, Container: cmp.Or(c.ContainerName, string(c.Container)), Severity: row.Severity, Title: row.Title, Command: row.Command, Primary: i == 0}
			g := d.definition(c)
			for _, h := range c.Route.Hops {
				s, _ := g.Step(h.Step)
				hop := Hop{Text: cmp.Or(h.Says, s.Says[h.Answer], h.Ask+": "+string(h.Answer)), Uncertain: h.Answer == decision.Uncertain}
				if j := h.Judgment; j != nil && j.Judged {
					hop.Value = fmt.Sprintf("%.2f", j.Probability)
				}
				item.Hops = append(item.Hops, hop)
			}
			item.Hops = append(item.Hops, Hop{Text: words.ProposalHop(c.Propose), Action: true})
			v.Cases = append(v.Cases, item)
		}
		return nil
	})
	return v, err
}
func (d *Desk) Status(ctx context.Context) (string, int, bool) {
	var n int
	err := d.uow.Read(ctx, func(r port.Repos) (err error) { n, err = r.Cases().WaitingCount(ctx); return err })
	if err != nil {
		return "", 0, false
	}
	if !d.configured.Load() {
		return "not configured", n, true
	}
	if d.o.Meter == nil {
		return "", 0, false
	}
	day, err := d.o.Meter.Today(ctx)
	if err != nil {
		return "", 0, false
	}
	return fmt.Sprintf("%d%% of today's cap", day.Percent()), n, true
}
func (d *Desk) Ask(ctx context.Context, id int, q string) (Answer, error) {
	claims, err := d.Service.Ask(ctx, id, q)
	return Answer{modelText(q, 500), claimsText(claims)}, err
}
func (d *Desk) EntryInsight(ctx context.Context, e ledger.EntryID) (EntryView, error) {
	i, err := d.Service.EntryInsight(ctx, e)
	v := EntryView{Title: i.Title, Explanation: claimsText(i.Claims)}
	if i.Case != 0 {
		v.AskTo, v.CaseTo = caseTo(i.Case), caseTo(i.Case)
	}
	return v, err
}
func (d *Desk) ProcessInsight(ctx context.Context, x ledger.ExecID) (ProcessView, error) {
	i, err := d.Service.ProcessInsight(ctx, x)
	if i.Case == 0 {
		return ProcessView{}, err
	}
	return ProcessView{"Case " + caseID(i.Case), caseTo(i.Case)}, err
}
