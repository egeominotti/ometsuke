package policies

import (
	"context"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/words"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

type Target struct{ Label, To string }
type Row struct {
	Name, Standing, What, Hooks, HookNote, HookTone, Did, Memory string
	Next                                                         Target
}
type ListView struct {
	Summary words.Sentence
	Rows    []Row
}
type OverviewRow struct{ Name, To, Mode, Note string }
type Overview struct {
	Clause words.Sentence
	Rows   []OverviewRow
}
type ProofStep struct {
	Step, Note string
	Done       bool
}
type Hook struct {
	Name, Tone string
	Attached   bool
}
type Match struct {
	At      time.Time
	Command string
}
type History struct {
	Title string
	Rows  []Match
}
type PolicyView struct {
	Name, Standing, Description, Meta, Text, Memory, WhyNot string
	Proof                                                   []ProofStep
	Hooks                                                   []Hook
	Would                                                   History
	CanEnforce                                              bool
}
type Program struct{ Command, Seen string }
type Warning struct {
	Title, Advice string
	Rows          []Program
}
type Fact struct{ Label, Value string }
type EnforceView struct {
	Name, Effect, SealedAs, WhyNot string
	CanEnforce, CanWatch           bool
	Warning                        *Warning
	Facts                          []Fact
}

// Console presents the service's validation result by policy name.
type Console struct{ *Service }

func (c Console) Validate(text string) (string, []policy.Problem) {
	spec, problems := c.Service.Validate(text)
	return spec.Name, problems
}
func (s *Service) Operator() string { return s.o.Operator }

func (s *Service) View(ctx context.Context) (ListView, error) {
	ps, err := s.List(ctx)
	if err != nil {
		return ListView{}, err
	}
	rows := make([]Row, 0, len(ps))
	for _, p := range ps {
		rows = append(rows, rowOf(p))
	}
	return ListView{Summary: summary(rows), Rows: rows}, nil
}
func (s *Service) Overview(ctx context.Context) (Overview, error) {
	ps, err := s.List(ctx)
	if err != nil {
		return Overview{}, err
	}
	o := Overview{Clause: words.Sentence{words.Text(" through " + quantity(uint64(len(ps)), "policy", "policies"))}}
	for _, p := range ps {
		r := rowOf(p)
		mode, note := r.Standing, r.Did
		switch mode {
		case "partly attached":
			mode, note = "partial", r.Hooks+" hooks attached"
		case "unproven":
			mode, note = "not loaded", r.HookNote
		case "not loaded":
			note = r.HookNote
		}
		o.Rows = append(o.Rows, OverviewRow{Name: r.Name, To: policyPath(r.Name), Mode: mode, Note: note})
	}
	return o, nil
}
func (s *Service) Enforcing(ctx context.Context) (string, bool) {
	ps, err := s.List(ctx)
	if err != nil {
		return "", false
	}
	var count uint64
	for _, p := range ps {
		if p.Status != nil && p.Status.Mode == policy.Enforce && (p.Status.State == policy.Enabled || p.Status.State == policy.PartlyEnabled) {
			count++
		}
	}
	return words.Count(count) + " of " + words.Count(uint64(len(ps))) + " policies", true
}
