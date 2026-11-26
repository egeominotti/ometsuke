package porttest

import (
	"slices"
	"sync"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

// PolicySchema supplies the known texts of a scenario. Text that the test
// has not registered cannot be loaded, even if it names a known policy.
type PolicySchema struct {
	mu    sync.RWMutex
	texts map[string]schemaAnswer
}
type schemaAnswer struct {
	spec     policy.Spec
	problems []policy.Problem
	watch    string
}

var _ port.PolicySchema = (*PolicySchema)(nil)

func NewPolicySchema() *PolicySchema { return &PolicySchema{texts: make(map[string]schemaAnswer)} }

// Accept registers both the original text and its prepared monitor version.
func (s *PolicySchema) Accept(spec policy.Spec, watch string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	spec.Hooks = slices.Clone(spec.Hooks)
	spec.Actions = slices.Clone(spec.Actions)
	s.texts[spec.Text] = schemaAnswer{spec: spec, watch: watch}
	spec.Text = watch
	s.texts[watch] = schemaAnswer{spec: spec, watch: watch}
}

// Refuse gives Parse the specific problems a scenario presents to the user.
func (s *PolicySchema) Refuse(text string, problems ...policy.Problem) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.texts[text] = schemaAnswer{problems: slices.Clone(problems)}
}

func (s *PolicySchema) Parse(text string) (policy.Spec, []policy.Problem) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.texts[text]
	if !ok {
		return policy.Spec{}, []policy.Problem{{Message: "Unknown policy text."}}
	}
	spec := a.spec
	spec.Hooks = slices.Clone(spec.Hooks)
	spec.Actions = slices.Clone(spec.Actions)
	return spec, slices.Clone(a.problems)
}

func (s *PolicySchema) InWatch(text string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if a, ok := s.texts[text]; ok && a.watch != "" && len(a.problems) == 0 {
		return a.watch, nil
	}
	return "", errs.Invalid("The policy could not be prepared", "")
}
