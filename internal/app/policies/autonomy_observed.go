package policies

import (
	"context"
	"slices"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

const candidateLifetime = 10 * time.Minute

func markUnverified(d *delegation, detail string) {
	for i := range d.Targets {
		d.Targets[i].State, d.Targets[i].Detail = "paused", detail
	}
}

// Read current counters for the bound ID without writing per event or
// producing a new form revision. The worker audits the first verified effect.
func (a *Autonomy) readCounters(ctx context.Context, d *delegation) {
	if d.State != "observing" {
		return
	}
	c, err := a.s.live()
	if err != nil || c.id != d.Session {
		d.State, d.Detail = "paused", "The live delegation session cannot be verified. Previously installed kernel policies may remain."
		markUnverified(d, d.Detail)
		return
	}
	if len(d.Targets) == 0 {
		return
	}
	rows, err := a.s.statuses(ctx, c)
	if err != nil {
		d.State, d.Detail = "paused", "The agent could not confirm the current load and counters."
		markUnverified(d, d.Detail)
		return
	}
	for i := range d.Targets {
		t := &d.Targets[i]
		if t.State == "review" && !a.currentReview(d, t, rows) {
			t.State, t.Detail = "paused", "The pending review expired or its exact monitor proof changed."
		}
		if t.State == "enforcing" {
			row, unique := named(rows, t.Enforcement.Name)
			if unique && matchesPolicy(row, t.Enforcement, policy.Enforce) && row.Counters.Override >= t.Blocked {
				t.Blocked = row.Counters.Override
			} else {
				t.State, t.Detail = "paused", "The applied policy or its counters cannot be verified."
			}
		}
		if row, unique := named(rows, t.Monitor.Name); unique && matchesPolicy(row, t.Monitor, policy.Watch) && row.Counters.MonitorOverride >= t.Before {
			t.Withheld = row.Counters.MonitorOverride - t.Before
		}
	}
}
func (a *Autonomy) retireExpired(ctx context.Context, d *delegation, c session) error {
	for i := len(d.Targets) - 1; i >= 0; i-- {
		t := &d.Targets[i]
		if t.Terminal || t.State != "proving" && t.State != "paused" || t.Enforcement.Name != "" || a.s.clock().Sub(t.SelectedAt) <= candidateLifetime {
			continue
		}
		target := t.Target
		if err := a.remove(ctx, c, d.Session, &t.Monitor); err != nil {
			if t.State != "paused" {
				if err := a.hold(ctx, d, t, "The monitoring window ended and the original policy could not be removed."); err != nil {
					return err
				}
			}
			continue
		}
		d.Targets = slices.Delete(d.Targets, i, i+1)
		if err := a.note(ctx, d, audit.ActAutonomyRemoved, target, "The ten-minute proof window ended. The exact monitor is absent and a target slot was released."); err != nil {
			return err
		}
		a.feed.managed(target, false)
	}
	return nil
}
