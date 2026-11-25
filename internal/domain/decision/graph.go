package decision

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// JudgePin is the judge, and its exact version, that a graph revision's
// thresholds were tuned on.
type JudgePin struct{ Name, Version string }

// Fields are what a graph file says, before it is validated. Steps are in
// the file's order.
type Fields struct {
	Name, About string
	Revision    int
	Judge       JudgePin
	Enter       string
	Settle      time.Duration
	Start       string
	Steps       []Step
}

// Graph is a validated decision graph: acyclic, every step reachable from
// its start, an action reachable, and a pinned judge when any step is
// judged. It is read through its methods, which return copies.
type Graph struct {
	f      Fields
	byName map[string]int
}

// NewGraph validates f. Each refusal is errs.ErrInvalid and names the
// graph, and the step when one is at fault.
func NewGraph(f Fields) (Graph, error) {
	f.Steps = slices.Clone(f.Steps)
	for i := range f.Steps {
		f.Steps[i] = f.Steps[i].clone()
	}
	g := Graph{f: f, byName: make(map[string]int, len(f.Steps))}
	if err := g.validate(); err != nil {
		return Graph{}, fmt.Errorf("graph %q: %w: %w", f.Name, err, errs.ErrInvalid)
	}
	return g, nil
}

// Name is the graph's name.
func (g Graph) Name() string { return g.f.Name }

// About says in a sentence what the graph is for.
func (g Graph) About() string { return g.f.About }

// Revision is the graph's revision, from 1.
func (g Graph) Revision() int { return g.f.Revision }

// Judge is the judge the revision is pinned to; zero when no step is
// judged and none was named.
func (g Graph) Judge() JudgePin { return g.f.Judge }

// Enter is the expression an entry must satisfy to enter the graph.
func (g Graph) Enter() string { return g.f.Enter }

// Settle is how long an entry waits, so that the entries after it exist,
// before it is walked.
func (g Graph) Settle() time.Duration { return g.f.Settle }

// Start is the name of the first step.
func (g Graph) Start() string { return g.f.Start }

// Step is the step named name.
func (g Graph) Step(name string) (Step, bool) {
	i, ok := g.byName[name]
	if !ok {
		return Step{}, false
	}
	return g.f.Steps[i].clone(), true
}

// Steps are the graph's steps in the file's order.
func (g Graph) Steps() []Step {
	out := make([]Step, len(g.f.Steps))
	for i, s := range g.f.Steps {
		out[i] = s.clone()
	}
	return out
}

func (g Graph) validate() error {
	f := g.f
	switch {
	case !namePattern.MatchString(f.Name):
		return fmt.Errorf("the name does not match %s", namePattern)
	case f.Revision < 1:
		return fmt.Errorf("revision %d is under 1", f.Revision)
	case len(f.Steps) == 0:
		return fmt.Errorf("it has no steps")
	case len(f.Steps) > maxSteps:
		return fmt.Errorf("it has %d steps, more than %d", len(f.Steps), maxSteps)
	case f.Settle < 0 || f.Settle > maxSettle:
		return fmt.Errorf("settle %v is outside 0 to %v", f.Settle, maxSettle)
	}
	judged := false
	for i, s := range f.Steps {
		switch {
		case !namePattern.MatchString(s.Name):
			return fmt.Errorf("step %q: the name does not match %s", s.Name, namePattern)
		case s.Name == Close:
			return fmt.Errorf("step %q: %q is the exit that closes, not a step's name", s.Name, Close)
		}
		if _, dup := g.byName[s.Name]; dup {
			return fmt.Errorf("step %q: two steps have this name", s.Name)
		}
		if err := s.validate(); err != nil {
			return fmt.Errorf("step %q: %w", s.Name, err)
		}
		g.byName[s.Name] = i
		judged = judged || s.Kind == KindJudged
	}
	if _, ok := g.byName[f.Start]; !ok {
		return fmt.Errorf("start %q is no step", f.Start)
	}
	for _, s := range f.Steps {
		for _, a := range sortedAnswers(s.Exits) {
			if to := s.Exits[a]; to != Close {
				if _, ok := g.byName[to]; !ok {
					return fmt.Errorf("step %q: the exit for %q names %q, which is no step and not %q", s.Name, a, to, Close)
				}
			}
		}
	}
	if err := g.validateShape(); err != nil {
		return err
	}
	if judged && !exactPin(f.Judge) {
		return fmt.Errorf("judge %q version %q: %s", f.Judge.Name, f.Judge.Version, exactPinWords)
	}
	return nil
}

// validateShape refuses a cycle, a step that cannot be reached from the
// start, and a graph from whose start no action can be reached.
func (g Graph) validateShape() error {
	const (
		unseen = iota
		open
		done
	)
	state := make([]int, len(g.f.Steps))
	var visit func(i int) error
	visit = func(i int) error {
		state[i] = open
		s := g.f.Steps[i]
		for _, a := range sortedAnswers(s.Exits) {
			to, ok := g.byName[s.Exits[a]]
			if !ok {
				continue // Close
			}
			switch state[to] {
			case open:
				return fmt.Errorf("step %q: the exit for %q leads back to %q, a cycle", s.Name, a, g.f.Steps[to].Name)
			case unseen:
				if err := visit(to); err != nil {
					return err
				}
			}
		}
		state[i] = done
		return nil
	}
	if err := visit(g.byName[g.f.Start]); err != nil {
		return err
	}
	action := false
	for i, s := range g.f.Steps {
		if state[i] == unseen {
			return fmt.Errorf("step %q cannot be reached from start %q", s.Name, g.f.Start)
		}
		action = action || s.Kind == KindAction
	}
	if !action {
		return fmt.Errorf("no action can be reached from start %q", g.f.Start)
	}
	return nil
}

// exactPin reports whether p names a judge and an exact version, not an
// alias that moves.
func exactPin(p JudgePin) bool {
	if strings.TrimSpace(p.Name) == "" || strings.TrimSpace(p.Version) == "" {
		return false
	}
	// A pin with spaces around it is not an exact name either; the alias
	// test ignores case, so jev-LATEST moves as jev-latest does.
	if p.Version != strings.TrimSpace(p.Version) {
		return false
	}
	v := strings.ToLower(p.Version)
	for _, alias := range []string{"latest", "preview"} {
		if v == alias || strings.HasSuffix(v, "-"+alias) {
			return false
		}
	}
	return true
}
