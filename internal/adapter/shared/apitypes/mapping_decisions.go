package apitypes

import "github.com/egeominotti/ometsuke/internal/app/cases"

// mapped keeps required arrays present on the wire even when empty.
func mapped[A, B any](src []A, f func(A) B) []B {
	out := make([]B, len(src))
	for i, v := range src {
		out[i] = f(v)
	}
	return out
}
func present[T comparable](v T) *T {
	var zero T
	if v == zero {
		return nil
	}
	return &v
}
func FromDecisions(v cases.Decisions) Decisions {
	return Decisions{Summary: FromSentence(v.Summary), Waiting: mapped(v.Waiting, func(r cases.WaitingCase) WaitingCase {
		return WaitingCase{ID: r.ID, Label: r.Label, To: r.To, At: r.At, Severity: r.Severity, Title: r.Title, Command: r.Command, Action: r.Action, Confidence: r.Confidence, Uncertain: r.Uncertain}
	}), Sealed: mapped(v.Sealed, func(r cases.SealedCase) SealedCase {
		return SealedCase{ID: r.ID, At: r.At, Verdict: HumanVerdict(r.Verdict), Title: r.Title, Reason: r.Reason, Action: r.Action, By: r.By}
	})}
}
func FromDeskOverview(v cases.Overview) DeskOverview {
	return DeskOverview{Clause: FromSentence(v.Clause), Cases: mapped(v.Cases, func(c cases.OverviewCase) DeskCase {
		return DeskCase{ID: c.ID, To: c.To, At: c.At, Severity: c.Severity, Container: c.Container, Title: c.Title, Command: c.Command, Primary: c.Primary, Hops: mapped(c.Hops, func(h cases.Hop) DeskHop {
			return DeskHop{Text: h.Text, Value: present(h.Value), Action: present(h.Action), Uncertain: present(h.Uncertain)}
		})}
	})}
}
func FromCaseAnswer(a cases.Answer) CaseAnswer {
	return CaseAnswer{Question: a.Question, Answer: FromSentence(a.Answer)}
}
func FromCase(v cases.Detail) Case {
	c := Case{ID: v.ID, Label: v.Label, Status: v.Status, Severity: v.Severity, OpenedAt: v.OpenedAt, Container: v.Container, Host: v.Host, Title: v.Title, Command: v.Command, Explanation: FromSentence(v.Explanation), ExplanationNote: v.ExplanationNote, Confidence: CaseConfidence{Value: v.Confidence.Value, Note: v.Confidence.Note}, Graph: CaseLink{Label: v.Graph.Label, To: v.Graph.To}, Backing: Reading{Text: v.Backing.Text, Tone: Tone(v.Backing.Tone)}, EvidenceNote: v.EvidenceNote, CanSeal: v.CanSeal, Seal: CaseSealView{ApproveLabel: v.Seal.ApproveLabel, LineageTo: v.Seal.LineageTo, Note: v.Seal.Note, ReasonDraft: v.Seal.ReasonDraft}, Ask: CaseAsk{Note: v.Ask.Note, Answers: mapped(v.Ask.Answers, FromCaseAnswer)}}
	c.Steps = mapped(v.Steps, func(s cases.Step) CaseStep {
		return CaseStep{Question: s.Question, Kind: s.Kind, Note: s.Note, Target: present(s.Target), Answer: present(s.Answer), Probability: s.Probability, Low: s.Low, High: s.High}
	})
	c.Evidence = mapped(v.Evidence, func(e cases.EvidenceRow) EvidenceRow {
		row := EvidenceRow{N: e.N, Text: e.Text}
		if !e.At.IsZero() {
			row.At, row.Kind, row.PID, row.Severity = &e.At, &e.Kind, &e.PID, &e.Severity
		}
		return row
	})
	if s := v.Sealed; s != nil {
		c.Sealed = &RecordedSeal{Verdict: HumanVerdict(s.Verdict), At: s.At, By: s.By, Reason: s.Reason}
	}
	return c
}
func FromEntryInsight(v cases.EntryView) EntryInsight {
	out := EntryInsight{Title: present(v.Title), AskTo: present(v.AskTo), CaseTo: present(v.CaseTo)}
	if len(v.Explanation) > 0 {
		s := FromSentence(v.Explanation)
		out.Explanation = &s
	}
	return out
}
func FromProcessInsight(v cases.ProcessView) ProcessInsight {
	return ProcessInsight{CaseLabel: present(v.CaseLabel), CaseTo: present(v.CaseTo)}
}
