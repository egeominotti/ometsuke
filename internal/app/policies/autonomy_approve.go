package policies

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/defense"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

func (a *Autonomy) currentReview(d *delegation, t *delegatedTarget, rows []policy.Status) bool {
	age := a.s.clock().Sub(t.ReviewedAt)
	if t.ReviewedAt.IsZero() || age < 0 || age > candidateLifetime || !defense.InScope(d.Scope, t.Target) || d.Approval.Check() != nil || d.Approval.Verdict != audit.Approved || len(t.Evidence) != 2 || t.Withheld == 0 {
		return false
	}
	observer, unique := named(rows, d.Observer.Name)
	monitor, known := named(rows, t.Monitor.Name)
	return unique && known && matchesPolicy(observer, d.Observer, observeMode) && matchesPolicy(monitor, t.Monitor, policy.Watch) && monitor.Counters.MonitorOverride >= t.LastProof && t.LastProof > t.Before
}
func reviewConflict() error {
	return errs.Conflict("The target review is no longer current", "Read the current evidence before approving this exact executable.")
}

// approve is called only from an operator-authenticated Change. Opening a
// review in the worker never prepares or installs an enforcement policy.
func (a *Autonomy) approve(ctx context.Context, d *delegation, q AutonomyChange, seal audit.Seal) error {
	if q.Scope != d.Scope || d.State != "observing" {
		return reviewConflict()
	}
	if q.Target != q.ConfirmTarget || !defense.InScope(q.Scope, q.Target) {
		return errs.Invalid("The executable confirmation does not match", "Type the complete path of the reviewed executable.")
	}
	i := slices.IndexFunc(d.Targets, func(t delegatedTarget) bool {
		return t.Target == q.Target && t.State == "review" && t.Enforcement.Name == ""
	})
	if i < 0 {
		return reviewConflict()
	}
	t := &d.Targets[i]
	c, err := a.s.live()
	if err != nil || c.id != d.Session {
		return errors.Join(reviewConflict(), a.pause(ctx, d, "The agent session changed before operator approval."))
	}
	rows, err := a.s.statuses(ctx, c)
	if err != nil || !a.currentReview(d, t, rows) {
		return errors.Join(reviewConflict(), a.hold(ctx, d, t, "The original monitor evidence is no longer current."))
	}
	t.Enforcement = assignedPolicy{Name: policyLabel("deny")}
	text, err := defense.SocketPolicy(t.Enforcement.Name, t.Target, true)
	if err != nil {
		return err
	}
	// Preserve the operator's target, reason and intended unique name before
	// the external operation. An interrupted Add is never retried blindly.
	t.State, t.Detail = "paused", "The operator sealed the exact response. Its kernel result has not yet been confirmed."
	rec := audit.Sealed(seal, audit.ActAutonomyApprove, q.Target, "monitor "+t.Monitor.Name+"; enforcement "+t.Enforcement.Name)
	if err := a.save(ctx, d, rec); err != nil {
		return err
	}
	done, cancel := finishing(ctx)
	defer cancel()
	rows, err = a.s.statuses(done, c)
	if err != nil || !a.currentReview(d, t, rows) {
		return errors.Join(reviewConflict(), a.hold(done, d, t, "The monitor proof changed after the seal. Inspect the reserved name before cleanup."))
	}
	row, err := a.install(done, c, &t.Enforcement, text, policy.Enforce)
	if err != nil {
		return errors.Join(err, a.hold(done, d, t, "The approved enforcement load could not be confirmed. Inspect its reserved name before cleanup."))
	}
	t.State, t.Detail, t.Blocked = "enforcing", "The kernel confirmed the operator-approved socket policy for this executable.", row.Counters.Override
	return a.note(done, d, audit.ActAutonomyApply, t.Target, fmt.Sprintf("%s Load %s, ID %d.", t.Detail, t.Enforcement.Name, t.Enforcement.ID))
}
