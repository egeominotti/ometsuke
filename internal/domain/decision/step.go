package decision

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Kind is what answers a step.
type Kind string

// The kinds of step.
const (
	// KindRead is answered by an expression over the entry and its process.
	KindRead Kind = "read"
	// KindJudged is answered by the judge: a probability against two
	// thresholds.
	KindJudged Kind = "judged"
	// KindInvestigated is answered by an LLM investigation of the screened
	// evidence before human review (J-7).
	KindInvestigated Kind = "investigated"
	// KindCheck is answered by an expression that also sees the route's
	// confidence so far.
	KindCheck Kind = "check"
	// KindAction proposes an action and waits for a person's seal.
	KindAction Kind = "action"
)

// Scope is which entries go with a judged step's question.
type Scope string

// The scopes of a judged step's evidence.
const (
	ScopeContainer   Scope = "container"
	ScopeProcessTree Scope = "process-tree"
)

// Evidence bounds the entries sent with a judged step's question: those of
// Scope, from the Window before the entry, at most MaxEntries of them.
type Evidence struct {
	Scope      Scope
	Window     time.Duration
	MaxEntries int
}

// The actions an action step can propose. Proposing never acts: every
// proposal waits for a person's seal.
const (
	ProposeIsolate = "isolate-container"
	ProposeKill    = "kill-process"
	ProposeFreeze  = "freeze-process"
	ProposeReview  = "review"
)

// Close is the exit that records the entry and ends the route.
const Close = "close"

// Step is one question of a graph. Which fields count depends on Kind:
// Expr for read and check; Proposition, Evidence and Thresholds for judged;
// Propose for action. Says holds a few words for the overview per answer
// taken, and Exits the step's name, or Close, that each answer leads to.
type Step struct {
	Name        string
	Kind        Kind
	Ask         string
	Expr        string
	Proposition string
	Evidence    Evidence
	Thresholds  Thresholds
	Propose     string
	Says        map[Answer]string
	Exits       map[Answer]string
}

// Bounds of a graph and its steps.
const (
	maxSteps      = 32
	maxEntries    = 40
	maxSaysRunes  = 40
	minWindow     = time.Second
	maxWindow     = time.Hour
	maxSettle     = time.Minute
	exactPinWords = "pin an exact version: thresholds are only valid for the version they were tuned on"
)

// namePattern is what a graph's or a step's name must match.
var namePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

// answerOrder is the order in which a step's answers are checked, so that
// a refusal names the same answer every time.
var answerOrder = []Answer{Yes, No, Uncertain}

// exitsOf is the answers each kind of step must have an exit for.
var exitsOf = map[Kind][]Answer{
	KindRead:         {Yes, No},
	KindCheck:        {Yes, No},
	KindJudged:       {Yes, No, Uncertain},
	KindInvestigated: {Yes, No, Uncertain},
	KindAction:       nil,
}

// validate checks what s says on its own; what its exits lead to is
// checked with the whole graph.
func (s Step) validate() error {
	want, known := exitsOf[s.Kind]
	switch {
	case !known:
		return fmt.Errorf("kind %q is not read, judged, investigated, check or action", s.Kind)
	case (s.Kind == KindRead || s.Kind == KindCheck) && strings.TrimSpace(s.Expr) == "":
		return fmt.Errorf("a %s step needs an expression", s.Kind)
	case s.Kind == KindJudged:
		if err := s.validateJudged(); err != nil {
			return err
		}
	case s.Kind == KindInvestigated:
		if err := s.validateInvestigated(); err != nil {
			return err
		}
	case s.Kind == KindAction && !slices.Contains([]string{ProposeIsolate, ProposeKill, ProposeFreeze, ProposeReview}, s.Propose):
		return fmt.Errorf("propose %q is not %s, %s, %s or %s", s.Propose, ProposeIsolate, ProposeKill, ProposeFreeze, ProposeReview)
	}
	if err := exactly(s.Exits, want, "exit"); err != nil {
		return err
	}
	for _, a := range sortedAnswers(s.Says) {
		if !slices.Contains(want, a) {
			return fmt.Errorf("words for %q, an answer the step has no exit for", a)
		}
		if n := utf8.RuneCountInString(s.Says[a]); n > maxSaysRunes {
			return fmt.Errorf("the words for %q are %d characters, more than %d", a, n, maxSaysRunes)
		}
	}
	return nil
}

func (s Step) validateJudged() error {
	if strings.TrimSpace(s.Proposition) == "" {
		return fmt.Errorf("a judged step needs a proposition")
	}
	if err := checkThresholds(s.Thresholds.No, s.Thresholds.Yes); err != nil {
		return err
	}
	return s.validateEvidence()
}

func (s Step) validateInvestigated() error {
	if strings.TrimSpace(s.Proposition) == "" {
		return fmt.Errorf("an investigated step needs a proposition")
	}
	return s.validateEvidence()
}

func (s Step) validateEvidence() error {
	e := s.Evidence
	switch {
	case e.Scope != ScopeContainer && e.Scope != ScopeProcessTree:
		return fmt.Errorf("evidence scope %q is not %s or %s", e.Scope, ScopeContainer, ScopeProcessTree)
	case e.Window < minWindow || e.Window > maxWindow:
		return fmt.Errorf("evidence window %v is outside %v to %v", e.Window, minWindow, maxWindow)
	case e.MaxEntries < 1 || e.MaxEntries > maxEntries:
		return fmt.Errorf("evidence max entries %d is outside 1 to %d", e.MaxEntries, maxEntries)
	}
	return nil
}

// exactly reports the first answer of want missing from m, or the first
// key of m that want does not hold.
func exactly(m map[Answer]string, want []Answer, what string) error {
	for _, a := range want {
		if _, ok := m[a]; !ok {
			return fmt.Errorf("no %s for %q", what, a)
		}
	}
	for _, a := range sortedAnswers(m) {
		if !slices.Contains(want, a) {
			if len(want) == 0 {
				return fmt.Errorf("an action has no %s, and this one has one for %q", what, a)
			}
			return fmt.Errorf("an %s for %q, which this kind of step does not answer", what, a)
		}
	}
	return nil
}

// sortedAnswers is the keys of m: the known answers in their order, then
// any other in sorted order.
func sortedAnswers(m map[Answer]string) []Answer {
	keys := slices.SortedFunc(maps.Keys(m), func(a, b Answer) int {
		ia, ib := slices.Index(answerOrder, a), slices.Index(answerOrder, b)
		if ia < 0 {
			ia = len(answerOrder)
		}
		if ib < 0 {
			ib = len(answerOrder)
		}
		if ia != ib {
			return ia - ib
		}
		return strings.Compare(string(a), string(b))
	})
	return keys
}

// clone is s with maps of its own, so that no caller can change a graph.
func (s Step) clone() Step {
	s.Says = maps.Clone(s.Says)
	s.Exits = maps.Clone(s.Exits)
	return s
}
