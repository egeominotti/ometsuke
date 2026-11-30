package fleet

import (
	"slices"
	"sync"
	"time"
)

type armedEnforce struct {
	enforcedAt time.Time
	revision   int64
	okBeats    int
	confirmed  bool
}

// DeadManSwitch guards newly enforced policies on a remote fleet agent.
// If hub connectivity is lost (consecutive heartbeat failures or timeout)
// before the policy is confirmed healthy, it returns the policy names to
// automatically revert back to monitor mode — preventing production lockouts.
type DeadManSwitch struct {
	timeout     time.Duration
	maxFailures int

	mu              sync.Mutex
	armed           map[string]*armedEnforce
	trippedRevision map[string]int64
	failures        int
}

// NewDeadManSwitch constructs a DeadManSwitch with sensible safety defaults.
func NewDeadManSwitch(timeout time.Duration, maxFailures int) *DeadManSwitch {
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	if maxFailures <= 0 {
		maxFailures = 3
	}
	return &DeadManSwitch{
		timeout:         timeout,
		maxFailures:     maxFailures,
		armed:           make(map[string]*armedEnforce),
		trippedRevision: make(map[string]int64),
	}
}

// Arm begins watching policyName at revision immediately after transitioning it to enforce mode.
func (d *DeadManSwitch) Arm(policyName string, revision int64, now time.Time) {
	if policyName == "" {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.armed[policyName] = &armedEnforce{
		enforcedAt: now.UTC(),
		revision:   revision,
	}
	if tripped, ok := d.trippedRevision[policyName]; ok && tripped != revision {
		delete(d.trippedRevision, policyName)
	}
}

// Disarm stops watching policyName and clears any tripped revision lock
// (for example when explicitly returned to monitor mode).
func (d *DeadManSwitch) Disarm(policyName string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.armed, policyName)
	delete(d.trippedRevision, policyName)
}

// ClearTripped removes a tripped-revision lockout for policyName.
func (d *DeadManSwitch) ClearTripped(policyName string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.trippedRevision, policyName)
}

// MarkRolledBack records that policyName was successfully reverted to monitor
// mode in Tetragon, latching its tripped revision and disarming rollback retries.
func (d *DeadManSwitch) MarkRolledBack(policyName string) {
	if policyName == "" {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if st, ok := d.armed[policyName]; ok {
		if st.revision > 0 {
			d.trippedRevision[policyName] = st.revision
		}
		delete(d.armed, policyName)
	}
}

// IsTripped reports whether the dead-man switch previously rolled back this
// exact policy revision so reconcile loops do not re-enforce a broken revision.
func (d *DeadManSwitch) IsTripped(policyName string, revision int64) bool {
	if policyName == "" || revision <= 0 {
		return false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.trippedRevision[policyName] == revision
}

// HeartbeatOK resets failure streaks and confirms armed policies that survived
// at least two consecutive healthy heartbeats or the configured grace window.
func (d *DeadManSwitch) HeartbeatOK(now time.Time) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.failures = 0
	nowUTC := now.UTC()
	for _, st := range d.armed {
		if st.confirmed {
			continue
		}
		st.okBeats++
		if st.okBeats >= 2 || nowUTC.Sub(st.enforcedAt) >= d.timeout {
			st.confirmed = true
		}
	}
}

// HeartbeatFailed records one failed hub heartbeat and returns the sorted list
// of unconfirmed enforced policies that must be rolled back to monitor mode.
// Policies stay armed until MarkRolledBack confirms Tetragon reverted them.
func (d *DeadManSwitch) HeartbeatFailed(now time.Time) []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.failures++
	nowUTC := now.UTC()
	var revert []string
	for name, st := range d.armed {
		if st.confirmed {
			continue
		}
		if d.failures >= d.maxFailures || nowUTC.Sub(st.enforcedAt) >= d.timeout {
			revert = append(revert, name)
		}
	}
	slices.Sort(revert)
	return revert
}

// Pending returns currently armed, unconfirmed policies (for diagnostics and tests).
func (d *DeadManSwitch) Pending() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	var out []string
	for name, st := range d.armed {
		if !st.confirmed {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}
