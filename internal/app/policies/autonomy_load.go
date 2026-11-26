package policies

import (
	"context"
	"errors"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

const observeMode policy.Mode = "observer"

// Only a newly generated name goes to Add. Existing live policies are never
// promoted by name. A refused Add grants no ownership.
func (a *Autonomy) install(ctx context.Context, c session, owned *assignedPolicy, text string, mode policy.Mode) (*policy.Status, error) {
	spec, problems := a.s.Validate(text)
	if len(problems) > 0 {
		return nil, policyProblems(problems)
	}
	if spec.Name != owned.Name || len(spec.Hooks) != 1 || owned.ID != 0 {
		return nil, unconfirmed()
	}
	if err := a.s.check(c); err != nil {
		return nil, err
	}
	// v1.8 can replace skipped or failed collections. Never choose a name
	// already visible in any state or domain, even for non-attached objects.
	rows, err := a.s.statuses(ctx, c)
	if err != nil {
		return nil, err
	}
	if existing, unique := named(rows, owned.Name); !unique || existing != nil {
		return nil, unconfirmed()
	}
	if err := c.AddPolicy(ctx, text); err != nil {
		return nil, err
	}
	row, err := a.s.managedStatus(ctx, c, owned.Name)
	if err != nil {
		return nil, err
	}
	candidate := assignedPolicy{Name: owned.Name, ID: row.ID}
	if !matchesPolicy(row, candidate, mode) {
		return nil, unconfirmed()
	}
	*owned = candidate
	return row, nil
}
func matchesPolicy(s *policy.Status, w assignedPolicy, mode policy.Mode) bool {
	if s == nil || w.ID == 0 || s.ID != w.ID || s.Name != w.Name || s.Domain != grpcDomain || s.Namespace != "" || s.Error != "" || s.State != policy.Enabled || len(s.Hooks) != 1 {
		return false
	}
	call := "security_socket_connect"
	if mode == observeMode {
		call = "tcp_connect"
		if s.Mode != policy.Watch && s.Mode != policy.WatchOnly {
			return false
		}
	} else if s.Mode != mode {
		return false
	}
	h := s.Hooks[0]
	return h.State == policy.HookLoaded && h.Section == "kprobes" && h.Index == 0 && h.Description == call
}
func named(rows []policy.Status, name string) (*policy.Status, bool) {
	var found *policy.Status
	for i := range rows {
		if rows[i].Name != name {
			continue
		}
		if found != nil || rows[i].Domain != grpcDomain || rows[i].Namespace != "" {
			return nil, false
		}
		found = &rows[i]
	}
	return found, true
}
func (a *Autonomy) cleanup(ctx context.Context, d *delegation) error {
	c, err := a.s.live()
	if err != nil || c.id == "" || c.socket != d.Socket {
		return a.cleanupPending(ctx, d)
	}
	var pending bool
	// Remove every verified enforcement before attempting passive monitors.
	for _, enforced := range []bool{true, false} {
		for i := range d.Targets {
			owned := &d.Targets[i].Monitor
			if enforced {
				owned = &d.Targets[i].Enforcement
			}
			if err := a.remove(ctx, c, d.Session, owned); err != nil {
				pending = true
			}
		}
	}
	if err := a.remove(ctx, c, d.Session, &d.Observer); err != nil || pending {
		return a.cleanupPending(ctx, d)
	}
	scope := d.Scope
	*d = delegation{GrantID: d.GrantID, State: "off", Detail: "The delegation is off. Its kernel policies were verified absent."}
	return a.note(ctx, d, audit.ActAutonomyRemoved, scope, d.Detail)
}
func (a *Autonomy) cleanupPending(ctx context.Context, d *delegation) error {
	markUnverified(d, "The delegation was revoked. Remaining loads need independent verification.")
	d.Detail = "New actions are disabled. Cleanup could not verify ownership or absence. Inspect the listed kernel policies and retry disarm."
	return a.note(ctx, d, audit.ActAutonomyPause, d.Scope, d.Detail)
}
func (a *Autonomy) remove(ctx context.Context, c session, ownerSession string, w *assignedPolicy) error {
	if w.Name == "" {
		return nil
	}
	rows, err := a.s.statuses(ctx, c)
	if err != nil {
		return err
	}
	row, unique := named(rows, w.Name)
	if !unique {
		return unconfirmed()
	}
	if row != nil {
		if w.ID == 0 || ownerSession != c.id || row.ID != w.ID {
			return unconfirmed()
		}
		if err := a.s.check(c); err != nil {
			return err
		}
		if err := c.DeletePolicy(ctx, w.Name); err != nil {
			return err
		}
		rows, err = a.s.statuses(ctx, c)
		if err != nil {
			return err
		}
		row, unique = named(rows, w.Name)
		if !unique || row != nil {
			return errors.New("policy still present after deletion")
		}
	}
	*w = assignedPolicy{}
	return nil
}
