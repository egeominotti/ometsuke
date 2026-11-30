package cases

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/words"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/disclosure"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func (d *Desk) Case(ctx context.Context, id int) (Detail, error) {
	// Wait for a draft outside the read transaction; all fields below come from one snapshot.
	d.Explanation(ctx, id)
	var v Detail
	err := d.uow.Read(ctx, func(r port.Repos) error {
		c, err := r.Cases().Get(ctx, id)
		if err != nil {
			return err
		}
		row, err := waitingRow(ctx, r, c)
		if err != nil {
			return err
		}
		state, x, err := storedExplanation(ctx, r, id)
		if err != nil {
			return err
		}
		v = Detail{ID: row.ID, Label: row.Label, Status: string(c.State), Severity: row.Severity, Container: cmp.Or(c.ContainerName, string(c.Container)), Host: c.Node, OpenedAt: c.OpenedAt, Title: row.Title, Command: row.Command, CanSeal: c.State == casework.Waiting, Explanation: claimsText(x.Claims), ExplanationNote: explanationNote(state), Backing: Reading{"No explanation to check", words.Info}, EvidenceNote: evidenceNote, Graph: Link{fmt.Sprintf("Graph %s, revision %d", c.Graph, c.Revision), "/graphs?graph=" + url.QueryEscape(c.Graph)}, Seal: SealForm{sealNote, c.ReasonDraft, "Approve", lineageTo(c)}, Ask: AskForm{Note: askNote}}
		if state == "" && d.explainer() != nil {
			v.ExplanationNote = "No explanation has been written for this case."
		}
		if k, n := x.Backed(); n > 0 {
			tone := words.Success
			if k < n {
				tone = words.Warning
			}
			v.Backing = Reading{fmt.Sprintf("%d of %d claims are backed by an entry", k, n), tone}
		}
		answers, err := r.Explanations().Answers(ctx, id)
		if err != nil {
			return err
		}
		for _, a := range answers {
			v.Ask.Answers = append(v.Ask.Answers, Answer{a.Question, claimsText(a.Claims)})
		}
		if c.Seal != nil {
			v.Sealed = &RecordedSeal{c.Seal.Verdict, c.Seal.At, c.Seal.By.Name, c.Seal.Reason}
		}
		v.Steps, v.Confidence = caseSteps(c, d.definition(c))
		for i, id := range c.Evidence {
			e, err := r.Entries().Get(ctx, id)
			n := i + 1
			if errors.Is(err, errs.ErrNotFound) {
				v.Evidence = append(v.Evidence, EvidenceRow{N: n, Text: "(no longer in the ledger)"})
				continue
			}
			if err != nil {
				return err
			}
			v.Evidence = append(v.Evidence, EvidenceRow{n, e.At, string(e.Kind), disclosure.EntryText(e), int(e.Process.PID), e.Severity.String()})
			if d.o.Screener != nil {
				doc := disclosure.NewDocument("", ledger.Container{}, []ledger.Entry{e}, disclosure.Default, d.o.Screener.Screen)
				if len(doc.Lines) > 0 && doc.Lines[0].Flagged {
					v.EvidenceNote += fmt.Sprintf(" Entry %d contains text that addresses a model. Ometsuke treats it as event data.", n)
				}
			}
		}
		return nil
	})
	return v, err
}
func caseSteps(c casework.Case, g decision.Graph) ([]Step, Confidence) {
	var steps []Step
	judged := 0
	missingJudgment := false
	for _, h := range c.Route.Hops {
		s, found := g.Step(h.Step)
		row := Step{Question: h.Ask, Answer: answerWords(h.Answer), Note: cmp.Or(h.Rule, s.Expr), Kind: words.StepKind(h.Kind, "", false)}
		if h.Kind == decision.KindJudged {
			j := h.Judgment
			pin := g.Judge()
			if j != nil {
				pin = j.Pin
			}
			row.Kind = words.StepKind(h.Kind, words.JudgeLabel(pin), false)
			if j == nil || !j.Judged {
				missingJudgment = true
				row.Answer, row.Note = "Not judged", notJudged(j)
			} else {
				judged++
				thresholds, scopeKind, entries := h.Thresholds, h.Scope, j.EvidenceEntries
				if scopeKind == "" && found {
					thresholds, scopeKind = s.Thresholds, s.Evidence.Scope
					if c.Also == 0 {
						entries = len(c.Evidence)
					}
				}
				if scopeKind != "" {
					scope := "container"
					if scopeKind == decision.ScopeProcessTree {
						scope = "process tree"
					}
					row.Probability, row.Low, row.High = &j.Probability, &thresholds.No, &thresholds.Yes
					row.Answer = ""
					noun := "entries"
					if entries == 1 {
						noun = "entry"
					}
					row.Note = fmt.Sprintf("Asked with %d %s of the %s.", entries, noun, scope)
					if h.Scope == "" && c.Also > 0 {
						row.Note = "Asked with entries of the " + scope + "."
					}
				} else {
					row.Note = fmt.Sprintf("The judge returned %.2f. This graph revision is no longer loaded.", j.Probability)
				}
			}
		}
		steps = append(steps, row)
	}
	proposal, target := c.Proposal()
	note := "This route calls for a person to review the evidence."
	switch c.Propose {
	case decision.ProposeIsolate:
		note = "Would cut its network and leave it running for inspection. Ometsuke does not do this itself."
	case decision.ProposeFreeze:
		note = "Would pause the process with SIGSTOP while preserving live memory for forensics. Ometsuke does not do this itself."
	case decision.ProposeKill:
		note = "Would end the process. Ometsuke does not do this itself."
	}
	steps = append(steps, Step{Kind: words.StepKind(decision.KindAction, "", false), Question: proposal, Target: cmp.Or(target, proposal), Note: note})
	noun := "judgments"
	if judged == 1 {
		noun = "judgment"
	}
	note = fmt.Sprintf("%d %s on the route.", judged, noun)
	if missingJudgment {
		note += " A step has no judge result."
	} else if c.Route.Uncertain() {
		note += " The judge was not sure."
	}
	return steps, Confidence{c.Route.Confidence(), note}
}
