package decide

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// GraphSource is a loaded decision graph's editable YAML and topology (J-9).
type GraphSource struct {
	Name     string
	Revision int
	About    string
	YAML     string
	Topology *Topology
}

// GraphValidation reports whether candidate graph YAML parses and compiles.
type GraphValidation struct {
	Valid    bool
	Name     string
	Revision int
	Problems []string
	Topology *Topology
}

// SaveGraphResult returns the newly saved and hot-reloaded graph revision.
type SaveGraphResult struct {
	Name     string
	Revision int
	YAML     string
	Topology *Topology
}

// SetOnGraphSaved registers a hook called whenever an operator seals a new
// graph revision so cases.Desk stays in sync without circular startup wiring.
func (s *Service) SetOnGraphSaved(fn func(decision.Graph)) {
	s.progMu.Lock()
	defer s.progMu.Unlock()
	s.opts.OnGraphSaved = fn
}

func (s *Service) findProgram(name string) (*program, bool) {
	for _, p := range s.loadedPrograms() {
		if p.Graph.Name() == name {
			return p, true
		}
	}
	return nil, false
}

// Source returns the YAML representation and topology of loaded graph name.
func (s *Service) Source(ctx context.Context, name string) (GraphSource, error) {
	if s.opts.Codec == nil {
		return GraphSource{}, errs.NotConfigured("Graph editor unavailable", "No graph YAML codec is configured.")
	}
	p, ok := s.findProgram(name)
	if !ok {
		return GraphSource{}, errs.ErrNotFound
	}
	raw, err := s.opts.Codec.Format(p.Graph)
	if err != nil {
		return GraphSource{}, err
	}
	var top *Topology
	err = s.store.Read(ctx, func(r port.Repos) (err error) {
		top, err = graphTopology(ctx, r.Cases(), p.Graph)
		return err
	})
	if err != nil {
		return GraphSource{}, err
	}
	return GraphSource{
		Name:     p.Graph.Name(),
		Revision: p.Graph.Revision(),
		About:    p.Graph.About(),
		YAML:     raw,
		Topology: top,
	}, nil
}

// ValidateYAML checks graph YAML syntax, graph invariants, and CEL expressions
// without mutating stored files or active evaluators.
func (s *Service) ValidateYAML(_ context.Context, yamlText string) GraphValidation {
	if s.opts.Codec == nil || s.engine == nil {
		return GraphValidation{Valid: false, Problems: []string{"Graph validator is not configured."}}
	}
	if strings.TrimSpace(yamlText) == "" {
		return GraphValidation{Valid: false, Problems: []string{"Graph YAML cannot be empty."}}
	}
	g, err := s.opts.Codec.Parse("editor.yaml", []byte(yamlText))
	if err != nil {
		return GraphValidation{Valid: false, Problems: []string{err.Error()}}
	}
	var problems []string
	if _, err := s.engine.Compile(g.Enter()); err != nil {
		problems = append(problems, fmt.Sprintf("enter.when: %v", err))
	}
	for _, step := range g.Steps() {
		if step.Kind == decision.KindRead || step.Kind == decision.KindCheck {
			if _, err := s.engine.Compile(step.Expr); err != nil {
				problems = append(problems, fmt.Sprintf("step %q: %v", step.Name, err))
			}
		}
	}
	if len(problems) > 0 {
		return GraphValidation{Valid: false, Name: g.Name(), Revision: g.Revision(), Problems: problems}
	}
	return GraphValidation{
		Valid:    true,
		Name:     g.Name(),
		Revision: g.Revision(),
		Topology: topologyPreview(g),
	}
}

// SaveGraph validates, atomically writes (0600), audits under an operator seal,
// and hot-reloads a decision graph revision (J-9).
func (s *Service) SaveGraph(ctx context.Context, name, yamlText, reason string) (SaveGraphResult, error) {
	if s.opts.Codec == nil || s.opts.Writer == nil || s.engine == nil {
		return SaveGraphResult{}, errs.NotConfigured("Graph saving unavailable", "No writable graphs directory is configured.")
	}
	s.saveMu.Lock()
	defer s.saveMu.Unlock()
	op := domainauth.OperatorName(ctx, s.opts.Operator)
	seal, err := audit.NewSeal(audit.Operator(op), s.clock().UTC(), audit.Approved, reason, "")
	if err != nil {
		return SaveGraphResult{}, err
	}
	g, err := s.opts.Codec.Parse(name+".yaml", []byte(yamlText))
	if err != nil {
		return SaveGraphResult{}, err
	}
	if g.Name() != name {
		return SaveGraphResult{}, errs.Invalid("Graph name mismatch", fmt.Sprintf("URL targets %q but YAML declares graph %q.", name, g.Name()))
	}
	prog, err := compileProgram(s.engine, g)
	if err != nil {
		return SaveGraphResult{}, errs.Invalid("Graph expression failed to compile", err.Error())
	}
	formatted, err := s.opts.Codec.Format(g)
	if err != nil {
		return SaveGraphResult{}, err
	}
	if err := s.opts.Writer.Write(name, formatted); err != nil {
		return SaveGraphResult{}, err
	}
	rec := audit.Sealed(seal, audit.ActGraphEdit, g.Name(), strconv.Itoa(g.Revision()))
	if err := s.store.Do(ctx, func(r port.Repos) error {
		_, err := r.Audit().Append(ctx, rec)
		return err
	}); err != nil {
		return SaveGraphResult{}, err
	}
	s.installProgram(prog)
	return SaveGraphResult{
		Name:     g.Name(),
		Revision: g.Revision(),
		YAML:     formatted,
		Topology: topologyPreview(g),
	}, nil
}

func (s *Service) installProgram(prog *program) {
	s.progMu.Lock()
	replaced := false
	for i, existing := range s.programs {
		if existing.Graph.Name() == prog.Graph.Name() {
			s.programs[i] = prog
			replaced = true
			break
		}
	}
	if !replaced {
		s.programs = append(s.programs, prog)
		slices.SortFunc(s.programs, func(a, b *program) int {
			return cmp.Compare(a.Graph.Name(), b.Graph.Name())
		})
	}
	cb := s.opts.OnGraphSaved
	s.progMu.Unlock()

	if cfg := s.judging.Load(); cfg != nil && prog.needsJudge {
		if _, ok := cfg.pins[prog.Graph.Judge()]; !ok {
			s.SetJudge(cfg.providers, cfg.whenBudgetOut)
		}
	}
	if cb != nil {
		cb(prog.Graph)
	}
}

func topologyPreview(g decision.Graph) *Topology {
	t := &Topology{Name: g.Name(), Revision: g.Revision(), Enter: g.Enter(), Start: g.Start(), Judge: g.Judge()}
	closes := false
	for _, s := range g.Steps() {
		rule := s.Expr
		switch s.Kind {
		case decision.KindJudged:
			rule = fmt.Sprintf("%s (no at %g, yes at %g)", s.Proposition, s.Thresholds.No, s.Thresholds.Yes)
		case decision.KindInvestigated:
			rule = s.Proposition
		case decision.KindAction:
			rule = s.Propose
		}
		t.Nodes = append(t.Nodes, GraphNode{s.Name, string(s.Kind), cmp.Or(s.Ask, s.Name), rule})
		for _, answer := range []decision.Answer{decision.Yes, decision.No, decision.Uncertain} {
			if to, ok := s.Exits[answer]; ok {
				t.Edges = append(t.Edges, GraphEdge{GraphHop{s.Name, to, answer}, s.Says[answer]})
				closes = closes || to == decision.Close
			}
		}
	}
	if closes {
		t.Nodes = append(t.Nodes, GraphNode{ID: decision.Close, Kind: "close", Label: "Record and close"})
	}
	return t
}
