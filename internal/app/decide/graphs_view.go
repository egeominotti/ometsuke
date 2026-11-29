package decide

import (
	"cmp"
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/words"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

type GraphView struct {
	Topology *Topology
	Graphs   []Tab
	Intro    string
	Steps    []DrawnStep
	Question Question
	Answers  Answers
}
type Tab struct {
	Name, Note, To string
	Selected       bool
}
type DrawnStep struct {
	Kind, Question, Rule, Onward string
	Exits                        []Exit
	Selected, Action             bool
}
type Exit struct{ When, Then string }
type Question struct {
	Title, JudgeNote, Proposition, Judge, Low, High, Between string
	Judges                                                   []string
}
type Answers struct {
	Title, Reached, BarLabel, Note string
	Parts                          []AnswerPart
}
type AnswerPart struct {
	Label string
	Value int
	Tone  string
}

// View draws the selected graph's longest route to an action, using the file's
// step order to break ties. Its readings belong to the selected revision.
func (s *Service) View(ctx context.Context, name string) (GraphView, error) {
	judging := s.judging.Load()
	states := s.graphStates(judging)
	slices.SortFunc(states, func(a, b GraphState) int { return strings.Compare(a.Graph.Name(), b.Graph.Name()) })
	v := GraphView{Question: Question{Title: "This graph asks no judged question"}}
	if len(states) == 0 {
		if name != "" {
			return v, errs.ErrNotFound
		}
		return v, nil
	}
	name = cmp.Or(name, states[0].Graph.Name())
	since := s.clock().Add(-7 * 24 * time.Hour)
	var found bool
	err := s.store.Read(ctx, func(r port.Repos) error {
		for _, state := range states {
			g := state.Graph
			selected := g.Name() == name
			step := ""
			var chosen decision.Step
			if selected {
				found = true
				v.Intro = g.About()
				v.Steps, chosen = draw(g)
				step = chosen.Name
				topology, err := graphTopology(ctx, r.Cases(), g)
				if err != nil {
					return err
				}
				v.Topology = topology
			}
			stats, err := r.Evaluations().GraphReadings(ctx, g.Name(), g.Revision(), step, since)
			if err != nil {
				return err
			}
			note := fmt.Sprintf("revision %d, in use, %d events in 7 days", g.Revision(), stats.Reached)
			if !state.Runnable {
				why := "configure " + g.Judge().Name + " in Settings"
				if state.Why == "pin-not-offered" {
					why = "the judge does not offer " + g.Judge().Version
				}
				note = fmt.Sprintf("revision %d, not judging: %s", g.Revision(), why)
			}
			v.Graphs = append(v.Graphs, Tab{g.Name(), note, "/graphs?graph=" + url.QueryEscape(g.Name()), selected})
			if selected && chosen.Name != "" {
				v.Question, v.Answers = judgedQuestion(g, chosen, stats, judging.names)
			}
		}
		if !found {
			return errs.ErrNotFound
		}
		return nil
	})
	return v, err
}

// Longest paths in this validated DAG are memoized, including branches
// that only close; visiting a shared suffix never expands it twice.
func longest(g decision.Graph) []decision.Step {
	ordered := g.Steps()
	memo := map[string][]decision.Step{}
	var from func(decision.Step) []decision.Step
	from = func(s decision.Step) []decision.Step {
		if p, ok := memo[s.Name]; ok {
			return p
		}
		var path []decision.Step
		if s.Kind == decision.KindAction {
			path = []decision.Step{s}
		} else {
			reachable := map[string]bool{}
			for _, target := range s.Exits {
				reachable[target] = true
			}
			var best []decision.Step
			for _, next := range ordered {
				if reachable[next.Name] {
					p := from(next)
					if len(p) > len(best) {
						best = p
					}
				}
			}
			if len(best) > 0 {
				path = append([]decision.Step{s}, best...)
			}
		}
		memo[s.Name] = path
		return path
	}
	start, _ := g.Step(g.Start())
	return from(start)
}

var drawAnswers = []decision.Answer{decision.No, decision.Uncertain, decision.Yes}

func draw(g decision.Graph) ([]DrawnStep, decision.Step) {
	path := longest(g)
	var out []DrawnStep
	var question decision.Step
	for i, s := range path {
		v := DrawnStep{Kind: words.StepKind(s.Kind, g.Judge().Name, true), Question: s.Ask, Rule: s.Expr}
		switch s.Kind {
		case decision.KindJudged:
			v.Rule = fmt.Sprintf("no at %.2f, yes at %.2f", s.Thresholds.No, s.Thresholds.Yes)
			if question.Name == "" {
				question = s
				v.Selected = true
			}
		case decision.KindInvestigated:
			v.Rule = s.Proposition
		case decision.KindAction:
			v.Action = true
			v.Rule = "never done without a person"
			v.Exits = []Exit{{"approved", "record the decision"}, {"rejected", "record the reason"}}
		}
		for _, a := range drawAnswers {
			target, ok := s.Exits[a]
			if !ok {
				continue
			}
			if i+1 < len(path) && target == path[i+1].Name && v.Onward == "" {
				v.Onward = string(a)
				continue
			}
			v.Exits = append(v.Exits, Exit{string(a), exitWords(g, target)})
		}
		out = append(out, v)
	}
	return out, question
}
func exitWords(g decision.Graph, target string) string {
	if target == decision.Close {
		return "record and close"
	}
	s, _ := g.Step(target)
	if s.Kind == decision.KindAction {
		return "propose to " + words.ProposalHop(s.Propose)
	}
	return "ask: " + s.Ask
}
func judgedQuestion(g decision.Graph, s decision.Step, v port.GraphReadings, judges []string) (Question, Answers) {
	judge := words.JudgeLabel(g.Judge())
	q := Question{Title: s.Ask, Judge: judge, JudgeNote: "judged by " + judge + ", pinned", Proposition: s.Proposition, Low: fmt.Sprintf("%.2f", s.Thresholds.No), High: fmt.Sprintf("%.2f", s.Thresholds.Yes), Between: exitWords(g, s.Exits[decision.Uncertain]), Judges: []string{judge}}
	for _, other := range judges {
		if other != g.Judge().Name {
			q.Judges = append(q.Judges, other)
		}
	}
	total := v.No + v.Uncertain + v.Yes
	events := "events"
	if total == 1 {
		events = "event"
	}
	a := Answers{Title: "How it answered in 7 days", Reached: fmt.Sprintf("%d %s reached this question.", total, events), BarLabel: fmt.Sprintf("%d no, %d uncertain, %d yes", v.No, v.Uncertain, v.Yes),
		Parts: []AnswerPart{{"No, " + exitWords(g, s.Exits[decision.No]), v.No, "muted"}, {"Uncertain, " + q.Between, v.Uncertain, words.Warning}, {"Yes, went on", v.Yes, words.Live}},
		Note:  fmt.Sprintf("People later rejected %d of the %d. Thresholds are only valid for the judge and version they were tuned on. After changing either, replay recorded events and compare the answers before trusting them.", v.Rejected, v.Yes)}
	return q, a
}
