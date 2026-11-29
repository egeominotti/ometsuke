// Package policies keeps checked copies and coordinates their sealed changes.
package policies

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

const grpcDomain = "grpc"

type Options struct {
	Operator, Dir string
	// Connection returns the supervisor's observation of its current session.
	Connection func() health.Connection
}

type Service struct {
	agent       func() (port.Agent, error)
	schema      port.PolicySchema
	uow         port.UnitOfWork
	clock       func() time.Time
	o           Options
	log         *slog.Logger
	profileWake chan struct{}
	runID       string
	mu          sync.Mutex
}

func New(agent func() (port.Agent, error), schema port.PolicySchema, uow port.UnitOfWork, clock func() time.Time, o Options, log *slog.Logger) *Service {
	if clock == nil {
		clock = time.Now
	}
	if log == nil {
		log = slog.Default()
	}
	return &Service{agent: agent, schema: schema, uow: uow, clock: clock, o: o, log: log, runID: rand.Text(), profileWake: make(chan struct{}, 1)}
}

func (s *Service) Validate(text string) (policy.Spec, []policy.Problem) { return s.schema.Parse(text) }

type session struct {
	port.Agent
	socket, id string
}

func (s *Service) connection() (socket, id string) {
	if s.o.Connection == nil {
		return "", ""
	}
	c := s.o.Connection()
	if c.State != health.ConnConnected || c.Socket == "" || c.Since.IsZero() {
		return "", ""
	}
	return c.Socket, fmt.Sprintf("%s/%s/%d", s.runID, c.Socket, c.Since.UnixNano())
}

func (s *Service) live() (session, error) {
	socket, id := s.connection()
	a, err := s.agent()
	if err != nil {
		return session{}, err
	}
	if _, now := s.connection(); now != id {
		return session{}, connectionChanged()
	}
	return session{Agent: a, socket: socket, id: id}, nil
}

func connectionChanged() error {
	return errs.Unavailable("The Tetragon connection changed", "Read the policy again.")
}

func (s *Service) check(a session) error {
	if _, id := s.connection(); a.id == "" || a.id != id {
		return connectionChanged()
	}
	return nil
}

func (s *Service) List(ctx context.Context) ([]policy.Policy, error) {
	a, err := s.live()
	if err != nil {
		return nil, err
	}
	rows, err := s.statuses(ctx, a)
	if err != nil {
		return nil, err
	}
	kept, err := s.copies(ctx)
	if err != nil {
		return nil, err
	}
	byName := make(map[string]*policy.Copy, len(kept))
	for i := range kept {
		byName[kept[i].Spec.Name] = &kept[i]
	}
	listed := make(map[string]int, len(rows))
	for _, row := range rows {
		listed[row.Name]++
	}
	out := make([]policy.Policy, 0, len(rows)+len(kept))
	for i := range rows {
		name := rows[i].Name
		out = append(out, observed(name, byName[name], &rows[i], a.id, listed[name] > 1))
	}
	for i := range kept {
		name := kept[i].Spec.Name
		if listed[name] == 0 {
			out = append(out, observed(name, &kept[i], nil, a.id, false))
		}
	}
	return out, nil
}

func (s *Service) Get(ctx context.Context, name string) (policy.Policy, error) {
	a, err := s.live()
	if err != nil {
		return policy.Policy{}, err
	}
	return s.get(ctx, a, name)
}

func (s *Service) get(ctx context.Context, a session, name string) (policy.Policy, error) {
	rows, err := s.statuses(ctx, a)
	if err != nil {
		return policy.Policy{}, err
	}
	copy, err := s.copy(ctx, name)
	if err != nil {
		return policy.Policy{}, err
	}
	var status *policy.Status
	for i := range rows {
		if rows[i].Name != name {
			continue
		}
		if status != nil {
			return policy.Policy{}, errs.Conflict("More than one policy uses this name", "The name alone cannot identify the policy.")
		}
		status = &rows[i]
	}
	if status == nil && copy == nil {
		return policy.Policy{}, fmt.Errorf("policy %q: %w", name, errs.ErrNotFound)
	}
	return observed(name, copy, status, a.id, false), nil
}

func (s *Service) statuses(ctx context.Context, a session) ([]policy.Status, error) {
	rows, err := a.Policies(ctx)
	if err != nil {
		return nil, err
	}
	if a.id != "" {
		if err := s.check(a); err != nil {
			return nil, err
		}
	}
	return rows, nil
}

func observed(name string, copy *policy.Copy, status *policy.Status, id string, ambiguous bool) policy.Policy {
	p := policy.Policy{Name: name, Copy: copy, Status: status, Session: id, Ambiguous: ambiguous}
	if copy != nil && !p.SameLoad() && copy.Enforce != nil {
		view := *copy
		view.Enforce = nil
		p.Copy = &view
	}
	return p
}

func statusForName(rows []policy.Status, name string) *policy.Status {
	if i := slices.IndexFunc(rows, func(p policy.Status) bool { return p.Name == name }); i >= 0 {
		return &rows[i]
	}
	return nil
}

func (s *Service) copies(ctx context.Context) (copies []policy.Copy, err error) {
	err = s.uow.Read(ctx, func(r port.Repos) (err error) {
		copies, err = r.Policies().List(ctx)
		return err
	})
	return copies, err
}

func (s *Service) copy(ctx context.Context, name string) (*policy.Copy, error) {
	var c policy.Copy
	err := s.uow.Read(ctx, func(r port.Repos) (err error) {
		c, err = r.Policies().Get(ctx, name)
		return err
	})
	if errors.Is(err, errs.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func newCopy(spec policy.Spec, problems []policy.Problem, at time.Time) policy.Copy {
	return policy.Copy{Spec: spec, Hash: fmt.Sprintf("%x", sha256.Sum256([]byte(spec.Text))), AddedAt: at, CheckedAt: at, Problems: problems}
}

func (s *Service) keep(ctx context.Context, c policy.Copy, records ...audit.Record) error {
	return s.uow.Do(ctx, func(r port.Repos) error {
		if err := r.Policies().Put(ctx, c); err != nil {
			return err
		}
		for _, record := range records {
			if _, err := r.Audit().Append(ctx, record); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) seal(ctx context.Context, reason string) (audit.Seal, error) {
	return audit.NewSeal(audit.Operator(domainauth.OperatorName(ctx, s.o.Operator)), s.clock(), audit.Approved, reason, "")
}
