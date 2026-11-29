package decision

// Judgment is the judge's answer to a judged step. Judged is false when no
// judgment was made, and Why then says why: for example "no-judge",
// "pin-not-offered", "budget" or "no-answer".
type Judgment struct {
	Judged      bool
	Probability float64
	Pin         JudgePin
	Why         string
	// EvidenceEntries is the number of numbered rows in the screened document.
	EvidenceEntries int `json:",omitempty"`
}

// Hop is one step on a route and the answer it gave. Judgment is set on
// the hops of judged steps only; a judged hop without one counts as not
// judged.
type Hop struct {
	Step     string
	Kind     Kind
	Ask      string
	Answer   Answer
	Judgment *Judgment
	// Preserve the visited revision, even if its YAML is later replaced.
	Rule       string     `json:",omitempty"`
	Says       string     `json:",omitempty"`
	Scope      Scope      `json:",omitempty"`
	Thresholds Thresholds `json:",omitzero"`
}

// Route is the hops an entry took through a graph, in order. An action
// step ends a route without a hop of its own.
type Route struct{ Hops []Hop }

// Confidence is the product, over the judged hops, of the probability of
// the answer taken: p for yes, 1 - p for no and p for uncertain. A hop
// whose step could not be judged contributes 0, so that a route that
// passed a question nobody answered is never confident. A route without a
// judged hop is 1.
func (r Route) Confidence() float64 {
	c := 1.0
	for _, h := range r.Hops {
		if h.Kind != KindJudged {
			continue
		}
		switch {
		case h.Judgment == nil || !h.Judgment.Judged:
			c = 0
		case h.Answer == No:
			c *= 1 - h.Judgment.Probability
		default:
			c *= h.Judgment.Probability
		}
	}
	return c
}

// Uncertain reports whether any judged or investigated hop answered uncertain,
// also one that could not be judged.
func (r Route) Uncertain() bool {
	for _, h := range r.Hops {
		if (h.Kind == KindJudged || h.Kind == KindInvestigated) && h.Answer == Uncertain {
			return true
		}
	}
	return false
}
