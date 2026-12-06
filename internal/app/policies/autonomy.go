package policies

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/assist"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
	"github.com/egeominotti/ometsuke/internal/domain/defense"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

const autonomyKey = "protection.delegated-sockets.v1"
const targetLimit = 4

type AutonomyTarget struct {
	Target, State, Detail, MonitorPolicy, EnforcementPolicy, Model string
	Withheld, Blocked                                              uint64
}
type AutonomyView struct {
	Revision, State, Scope, Operator, Reason, Detail, ObserverPolicy string
	Target, MonitorPolicy, EnforcementPolicy, Model                  string
	Withheld, Blocked                                                uint64
	OperatorAvailable, AgentConnected, Saturated                     bool
	Capacity                                                         int
	Targets                                                          []AutonomyTarget
}
type AutonomyChange struct{ Revision, Action, Scope, ConfirmScope, Reason, Target, ConfirmTarget string }
type assignedPolicy struct {
	Name string
	ID   uint64
}
type delegatedTarget struct {
	ReviewedAt  time.Time
	SelectedAt  time.Time
	NextAttempt time.Time
	Attempts    int
	LastProof   uint64
	Terminal    bool
	AutonomyTarget
	Monitor, Enforcement assignedPolicy
	Before               uint64
	Evidence             []string
}
type delegation struct {
	GrantID                                         string
	Revision, Session, Socket, State, Detail, Scope string
	Approval                                        audit.Seal
	Observer                                        assignedPolicy
	Targets                                         []delegatedTarget
}
type Autonomy struct {
	running map[string]bool
	s       *Service
	feed    *AutonomyFeed
	assess  func(context.Context) (assist.AutonomousAssessment, error)
	mu      sync.Mutex
	wake    chan struct{}
}

func NewAutonomy(s *Service, f *AutonomyFeed, assess func(context.Context) (assist.AutonomousAssessment, error)) *Autonomy {
	return &Autonomy{running: make(map[string]bool), s: s, feed: f, assess: assess, wake: make(chan struct{}, 1)}
}
func (a *Autonomy) read(ctx context.Context) (d delegation, err error) {
	err = a.s.uow.Read(ctx, func(r port.Repos) error {
		text, err := r.Settings().Get(ctx, autonomyKey)
		if errors.Is(err, errs.ErrNotFound) {
			d = delegation{Revision: "initial", State: "off"}
			return nil
		}
		if err != nil {
			return err
		}
		return json.Unmarshal([]byte(text), &d)
	})
	return
}
func (a *Autonomy) save(ctx context.Context, d *delegation, rec audit.Record) error {
	d.Revision = rand.Text()
	rec.Detail = "grant " + d.GrantID + " revision " + d.Revision + " " + rec.Detail
	raw, err := json.Marshal(d)
	if err != nil {
		return err
	}
	return a.s.uow.Do(ctx, func(r port.Repos) error {
		if err := r.Settings().Put(ctx, autonomyKey, string(raw)); err != nil {
			return err
		}
		_, err := r.Audit().Append(ctx, rec)
		return err
	})
}
func (a *Autonomy) note(ctx context.Context, d *delegation, action audit.Action, subject, detail string) error {
	return a.save(ctx, d, audit.ByOmetsuke(a.s.clock(), action, subject, "", detail))
}
func (a *Autonomy) view(ctx context.Context, d delegation) AutonomyView {
	_, session := a.s.connection()
	v := AutonomyView{Revision: d.Revision, State: d.State, Scope: d.Scope, Operator: d.Approval.By.Name, Reason: d.Approval.Reason, Detail: d.Detail, ObserverPolicy: d.Observer.Name, OperatorAvailable: strings.TrimSpace(domainauth.OperatorName(ctx, a.s.o.Operator)) != "", AgentConnected: session != "", Capacity: targetLimit, Targets: []AutonomyTarget{}, Saturated: len(d.Targets) >= targetLimit}
	for _, t := range d.Targets {
		out := t.AutonomyTarget
		out.MonitorPolicy = t.Monitor.Name
		out.EnforcementPolicy = t.Enforcement.Name
		v.Targets = append(v.Targets, out)
	}
	if len(v.Targets) > 0 {
		first := v.Targets[0]
		v.Target, v.MonitorPolicy, v.EnforcementPolicy, v.Model = first.Target, first.MonitorPolicy, first.EnforcementPolicy, first.Model
		v.Withheld, v.Blocked = first.Withheld, first.Blocked
	}
	if v.State == "observing" {
		for _, phase := range []string{"review", "enforcing", "assessing", "proving"} {
			if slices.ContainsFunc(v.Targets, func(t AutonomyTarget) bool { return t.State == phase }) {
				v.State = phase
				break
			}
		}
	}
	return v
}
func (a *Autonomy) View(ctx context.Context) (AutonomyView, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.read(ctx)
	if err == nil {
		a.readCounters(ctx, &d)
	}
	return a.view(ctx, d), err
}
func (a *Autonomy) Change(ctx context.Context, q AutonomyChange) (AutonomyView, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, err := a.read(ctx)
	if err != nil {
		return AutonomyView{}, err
	}
	if d.Revision != q.Revision {
		return AutonomyView{}, errs.Conflict("The delegation changed", "Read the latest state before sealing this change.")
	}
	if !defense.ValidScope(q.Scope) || q.Scope != q.ConfirmScope {
		return AutonomyView{}, errs.Invalid("The directory confirmation does not match", "Type the exact canonical temporary directory.")
	}
	seal, err := a.s.seal(ctx, q.Reason)
	if err != nil {
		return AutonomyView{}, err
	}
	switch q.Action {
	case "arm":
		if d.State != "off" {
			return AutonomyView{}, errs.Conflict("A delegation is already active", "Disarm and verify cleanup before choosing a new directory.")
		}
		if err = a.arm(ctx, &d, q.Scope, seal); err != nil {
			return AutonomyView{}, err
		}
	case "approve":
		if err = a.approve(ctx, &d, q, seal); err != nil {
			return AutonomyView{}, err
		}
	case "disarm":
		if d.State == "off" || d.Scope != q.Scope {
			return AutonomyView{}, errs.Conflict("This directory is not delegated", "Read the current delegation.")
		}
		d.State, d.Detail = "cleanup", "Delegation revoked. Verifying the removal of its kernel policies."
		if err = a.save(ctx, &d, audit.Sealed(seal, audit.ActAutonomyDisarm, d.Scope, "")); err != nil {
			return AutonomyView{}, err
		}
		a.feed.stop()
		done, cancel := finishing(ctx)
		defer cancel()
		if err = a.cleanup(done, &d); err != nil {
			return AutonomyView{}, err
		}
	default:
		return AutonomyView{}, errs.Invalid("Unknown delegation action", "Choose arm, approve or disarm.")
	}
	select {
	case a.wake <- struct{}{}:
	default:
	}
	return a.view(ctx, d), nil
}
func policyLabel(role string) string {
	return "ometsuke-auto-" + role + "-" + strings.ToLower(rand.Text())
}
func (a *Autonomy) arm(ctx context.Context, d *delegation, scope string, seal audit.Seal) error {
	live, err := a.s.live()
	if err != nil {
		return err
	}
	if err = a.s.check(live); err != nil {
		return err
	}
	*d = delegation{State: "paused", Scope: scope, Session: live.id, GrantID: rand.Text(), Socket: live.socket, Approval: seal, Observer: assignedPolicy{Name: policyLabel("observe")}, Detail: "Observer installation requested. Ownership must be verified before collecting evidence."}
	text, err := defense.Observer(d.Observer.Name, scope)
	if err != nil {
		return err
	}
	if err = a.save(ctx, d, audit.Sealed(seal, audit.ActAutonomyArm, scope, "")); err != nil {
		return err
	}
	done, cancel := finishing(ctx)
	defer cancel()
	if _, err = a.install(done, live, &d.Observer, text, observeMode); err != nil {
		return a.pause(done, d, "The observation policy could not be confirmed. Inspect the reserved name before retrying.")
	}
	d.State, d.Detail = "observing", "Watching for fresh executions and subsequent TCP observations within the delegated directory."
	if err = a.note(done, d, audit.ActAutonomyObserve, d.Observer.Name, d.Detail); err != nil {
		return err
	}
	a.feed.start(scope, d.Observer.Name, a.s.clock())
	return nil
}
func (a *Autonomy) pause(ctx context.Context, d *delegation, detail string) error {
	a.feed.stop()
	markUnverified(d, detail)
	d.State, d.Detail = "paused", detail
	return a.note(ctx, d, audit.ActAutonomyPause, d.Scope, detail)
}
