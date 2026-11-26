package policies

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/assist"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/defense"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

// A Check reserves at most one paid assessment. The provider runs outside the
// control mutex so disarm can revoke the delegation while a reply is pending.
func (a *Autonomy) Check(ctx context.Context) error {
	a.mu.Lock()
	job, err := a.advance(ctx)
	if job != nil {
		a.running[job.monitor] = true
	}
	a.mu.Unlock()
	if err != nil || job == nil {
		return err
	}
	var reply assist.AutonomousAssessment
	var assessmentErr error = errs.ErrNotConfigured
	if a.assess != nil {
		read, cancel := context.WithTimeout(ctx, 75*time.Second)
		reply, assessmentErr = a.assess(read)
		if read.Err() != nil {
			assessmentErr = read.Err()
		}
		cancel()
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	defer delete(a.running, job.monitor)
	if err := ctx.Err(); err != nil {
		// Cancellation withdraws any reply. Release the paid reservation state
		// so a still-running delegation can recover on a new verified match.
		done, cancel := finishing(ctx)
		defer cancel()
		return errors.Join(err, a.complete(done, *job, assist.AutonomousAssessment{}, err))
	}
	return a.complete(ctx, *job, reply, assessmentErr)
}

type assessmentJob struct{ session, monitor string }

func (a *Autonomy) advance(ctx context.Context) (*assessmentJob, error) {
	d, err := a.read(ctx)
	if err != nil || d.State != "observing" {
		return nil, err
	}
	c, err := a.s.live()
	if err != nil || c.id == "" || c.id != d.Session {
		return nil, a.pause(ctx, &d, "The agent session changed. New actions have stopped. Previously installed kernel policies may remain.")
	}
	rows, err := a.s.statuses(ctx, c)
	if err != nil {
		return nil, a.pause(ctx, &d, "The agent could not confirm its installed policies. New actions have stopped.")
	}
	observer, ok := named(rows, d.Observer.Name)
	if !ok || !matchesPolicy(observer, d.Observer, observeMode) {
		return nil, a.pause(ctx, &d, "The delegated observer is missing, replaced or incomplete. New actions have stopped.")
	}
	if err := a.retireExpired(ctx, &d, c); err != nil {
		return nil, err
	}
	for i := range d.Targets {
		t := &d.Targets[i]
		switch t.State {
		case "assessing":
			if !a.running[t.Monitor.Name] {
				if t.Enforcement.Name != "" {
					err = a.hold(ctx, &d, t, "Installation was requested but the result was not durably confirmed. Inspect the reserved enforcement name. No new installation will be attempted.")
				} else {
					err = a.assessmentHold(ctx, &d, t, assist.AutonomousAssessment{}, context.Canceled)
				}
				if err != nil {
					return nil, err
				}
			}
		case "review":
			if !a.currentReview(&d, t, rows) {
				if err := a.hold(ctx, &d, t, "The pending review expired or its exact monitor proof changed."); err != nil {
					return nil, err
				}
			}
		case "enforcing":
			row, unique := named(rows, t.Enforcement.Name)
			if !unique || !matchesPolicy(row, t.Enforcement, policy.Enforce) || row.Counters.Override < t.Blocked {
				if err := a.hold(ctx, &d, t, "The applied policy or its counters changed. Its effect is unverified."); err != nil {
					return nil, err
				}
			} else if t.Blocked == 0 && row.Counters.Override > 0 {
				t.Blocked = row.Counters.Override
				if err := a.note(ctx, &d, audit.ActAutonomyEffect, t.Target, "A new kernel socket override was observed for this exact policy."); err != nil {
					return nil, err
				}
			}
		case "proving":
			row, unique := named(rows, t.Monitor.Name)
			if !unique || !matchesPolicy(row, t.Monitor, policy.Watch) || row.Counters.MonitorOverride < t.Before || row.Counters.MonitorOverride < t.LastProof {
				if err := a.hold(ctx, &d, t, "The exact monitor load or its counters changed. The response is on hold."); err != nil {
					return nil, err
				}
			} else if row.Counters.MonitorOverride > max(t.Before, t.LastProof) && !a.s.clock().Before(t.NextAttempt) {
				t.Attempts++
				t.LastProof = row.Counters.MonitorOverride
				t.Withheld = row.Counters.MonitorOverride - t.Before
				t.State, t.Detail = "assessing", "A new withheld override was verified. Requesting a bounded assessment."
				if err := a.note(ctx, &d, audit.ActAutonomyAssess, t.Target, t.Detail+" Sources "+strings.Join(t.Evidence, ", ")); err != nil {
					return nil, err
				}
				return &assessmentJob{d.Session, t.Monitor.Name}, nil
			}
		}
	}
	if len(d.Targets) >= targetLimit {
		return nil, nil
	}
	for _, signal := range a.feed.signals(d.Scope, d.Observer.Name, a.s.clock()) {
		if signal.Kind != ledger.SignalTemporaryTCP || !defense.InScope(d.Scope, signal.Target) || slices.ContainsFunc(d.Targets, func(t delegatedTarget) bool { return t.Target == signal.Target }) {
			continue
		}
		if err := a.watch(ctx, &d, c, signal); err != nil {
			return nil, err
		}
		if len(d.Targets) >= targetLimit {
			break
		}
	}
	return nil, nil
}
func (a *Autonomy) watch(ctx context.Context, d *delegation, c session, signal ledger.ThreatSignal) error {
	t := delegatedTarget{SelectedAt: a.s.clock(), Target: signal.Target, State: "paused", Detail: "Installing the exact monitoring policy.", Monitor: assignedPolicy{Name: policyLabel("watch")}}
	for _, id := range signal.Entries {
		t.Evidence = append(t.Evidence, string(id))
	}
	d.Targets = append(d.Targets, t)
	entry := &d.Targets[len(d.Targets)-1]
	if err := a.note(ctx, d, audit.ActAutonomyProve, t.Target, "Fresh same-execution observations "+strings.Join(t.Evidence, ", ")+" selected the exact monitor "+t.Monitor.Name+"."); err != nil {
		return err
	}
	a.feed.managed(t.Target, true)
	text, err := defense.SocketPolicy(t.Monitor.Name, t.Target, false)
	if err != nil {
		return a.hold(ctx, d, entry, "The scoped monitoring template could not be prepared.")
	}
	row, err := a.install(ctx, c, &entry.Monitor, text, policy.Watch)
	if err != nil {
		return a.hold(ctx, d, entry, "The exact monitor could not be verified. Check its reserved policy name.")
	}
	entry.Before = row.Counters.MonitorOverride
	entry.State, entry.Detail = "proving", "All monitor hooks are attached. Waiting for a fresh withheld socket override."
	return a.note(ctx, d, audit.ActAutonomyProve, t.Target, entry.Detail)
}
func (a *Autonomy) hold(ctx context.Context, d *delegation, t *delegatedTarget, detail string) error {
	t.State, t.Detail = "paused", detail
	return a.note(ctx, d, audit.ActAutonomyPause, t.Target, detail)
}
func (a *Autonomy) complete(ctx context.Context, job assessmentJob, reply assist.AutonomousAssessment, assessmentErr error) error {
	d, err := a.read(ctx)
	if err != nil {
		return err
	}
	if d.State != "observing" || d.Session != job.session {
		return nil
	}
	i := slices.IndexFunc(d.Targets, func(t delegatedTarget) bool { return t.State == "assessing" && t.Monitor.Name == job.monitor })
	if i < 0 {
		return nil
	}
	t := &d.Targets[i]
	t.Model = reply.Model
	if assessmentErr != nil || !reply.Approved {
		return a.assessmentHold(ctx, &d, t, reply, assessmentErr)
	}
	c, err := a.s.live()
	if err != nil || c.id != d.Session {
		return a.pause(ctx, &d, "The agent session changed during assessment.")
	}
	rows, err := a.s.statuses(ctx, c)
	if err != nil {
		return a.pause(ctx, &d, "The agent could not confirm the proof after assessment.")
	}
	t.ReviewedAt = a.s.clock()
	if !a.currentReview(&d, t, rows) {
		return a.hold(ctx, &d, t, "The scoped load or its fresh monitor evidence changed during assessment.")
	}
	t.State, t.Detail = "review", "The model matched all four observations. An operator must approve socket rejection for this exact executable."
	return a.note(ctx, &d, audit.ActAutonomyAssess, t.Target, t.Detail+" Reviewer "+reply.Model+" cited 1, 2, 3 and 4.")

}
func (a *Autonomy) Run(ctx context.Context) {
	for ctx.Err() == nil {
		check, cancel := context.WithTimeout(ctx, 90*time.Second)
		err := a.Check(check)
		cancel()
		if err != nil && ctx.Err() == nil {
			a.s.log.Warn("delegated socket protection check failed", "err", err)
		}
		a.mu.Lock()
		d, readErr := a.read(ctx)
		a.mu.Unlock()
		var next <-chan time.Time
		if readErr != nil || d.State == "observing" {
			next = time.After(time.Second)
		}
		select {
		case <-ctx.Done():
			return
		case <-a.wake:
		case <-next:
		}
	}
}
