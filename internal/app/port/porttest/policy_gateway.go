package porttest

import (
	"context"
	"fmt"
	"slices"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

// policyStore is shared by all connections to the fake. The agent mutex
// protects it; its schema can be the shared fake or the real policy parser.
type policyStore struct {
	schema port.PolicySchema
	rows   []policy.Status
	nextID uint64
	fail   map[string]error
}

func (a *Agent) SetPolicySchema(schema port.PolicySchema) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.policies.schema = schema
}
func (a *Agent) FailNext(method string, err error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.policies.fail == nil {
		a.policies.fail = make(map[string]error)
	}
	a.policies.fail[method] = err
}

func (c *Conn) policyCall(ctx context.Context, method string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if c.closed {
		return errAgentClosed
	}
	err := c.a.policies.fail[method]
	delete(c.a.policies.fail, method)
	return err
}

func (c *Conn) Policies(ctx context.Context) ([]policy.Status, error) {
	c.a.mu.Lock()
	defer c.a.mu.Unlock()
	if err := c.policyCall(ctx, "ListTracingPolicies"); err != nil {
		return nil, err
	}
	out := slices.Clone(c.a.policies.rows)
	for i := range out {
		out[i].Hooks = slices.Clone(out[i].Hooks)
	}
	return out, nil
}

func (s *policyStore) index(name string) int {
	return slices.IndexFunc(s.rows, func(p policy.Status) bool { return p.Name == name })
}
func (c *Conn) AddPolicy(ctx context.Context, text string) error {
	c.a.mu.Lock()
	defer c.a.mu.Unlock()
	if err := c.policyCall(ctx, "AddTracingPolicy"); err != nil {
		return err
	}
	s := &c.a.policies
	if s.schema == nil {
		return errs.Unavailable("Tetragon refused the policy", "the test agent needs a policy schema")
	}
	spec, problems := s.schema.Parse(text)
	if len(problems) > 0 {
		return errs.Unavailable("Tetragon refused the policy", problems[0].Message)
	}
	if s.index(spec.Name) >= 0 {
		return errs.Unavailable("Tetragon refused the policy", "failed to add tracing policy {"+spec.Name+"  grpc}, a sensor collection with the key already exists")
	}
	mode := policy.WatchOnly
	if spec.Enforces() {
		mode = policy.Watch
		if spec.DeclaredMode == policy.Enforce {
			mode = policy.Enforce
		}
	}
	s.nextID++
	p := policy.Status{ID: s.nextID, Name: spec.Name, Domain: "grpc", State: policy.Enabled, Mode: mode}
	for i, h := range spec.Hooks {
		p.Hooks = append(p.Hooks, policy.Hook{Index: uint32(i), Section: h.Section, Description: h.Call, State: policy.HookLoaded})
	}
	s.rows = append(s.rows, p)
	return nil
}
func (c *Conn) DeletePolicy(ctx context.Context, name string) error {
	c.a.mu.Lock()
	defer c.a.mu.Unlock()
	if err := c.policyCall(ctx, "DeleteTracingPolicy"); err != nil {
		return err
	}
	s := &c.a.policies
	i := s.index(name)
	if i < 0 {
		return fmt.Errorf("%w: policy %q", errs.ErrNotFound, name)
	}
	s.rows = slices.Delete(s.rows, i, i+1)
	return nil
}
func (c *Conn) SetPolicyMode(ctx context.Context, name string, mode policy.Mode) error {
	if mode != policy.Watch && mode != policy.Enforce {
		return fmt.Errorf("%w: invalid policy mode %q", errs.ErrInvalid, mode)
	}
	c.a.mu.Lock()
	defer c.a.mu.Unlock()
	if err := c.policyCall(ctx, "ConfigureTracingPolicy"); err != nil {
		return err
	}
	s := &c.a.policies
	i := s.index(name)
	if i < 0 {
		return fmt.Errorf("%w: policy %q", errs.ErrNotFound, name)
	}
	if s.rows[i].Mode == policy.WatchOnly {
		return errs.Unavailable("Tetragon refused the policy", "cannot set policy mode on a policy that is monitor only")
	}
	s.rows[i].Mode = mode
	return nil
}
func (a *Agent) SetCounters(name string, counters policy.Counters) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	i := a.policies.index(name)
	if i < 0 {
		return false
	}
	a.policies.rows[i].Counters = counters
	return true
}
func (a *Agent) SetHook(name string, index int, state policy.HookState) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	i := a.policies.index(name)
	if i < 0 || index < 0 || index >= len(a.policies.rows[i].Hooks) {
		return false
	}
	row := &a.policies.rows[i]
	row.Hooks[index].State = state
	row.State = policy.Enabled
	if slices.ContainsFunc(row.Hooks, func(h policy.Hook) bool { return h.State != policy.HookLoaded }) {
		row.State = policy.PartlyEnabled
	}
	return true
}
