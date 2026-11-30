package fleet

import (
	"slices"
	"sync"
	"time"
)

type armedEnforce struct {
	enforcedAt time.Time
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

	mu       sync.Mutex
	armed    map[string]*armedEnforce
	failures int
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
		timeout:     timeout,
		maxFailures: maxFailures,
		armed:       make(map[string]*armedEnforce),
	}
}

// Arm begins watching policyName immediately after transitioning it to enforce mode.
func (d *DeadManSwitch) Arm(policyName string, now time.Time) {
	if policyName == "" {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.armed[policyName] = &armedEnforce{enforcedAt: now.UTC()}
}

// Disarm stops watching policyName (for example when explicitly returned to monitor mode).
func (d *DeadManSwitch) Disarm(policyName string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.armed, policyName)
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
	for _, name := range revert {
		delete(d.armed, name)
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
