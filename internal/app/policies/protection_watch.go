package policies

import (
	"context"
	"fmt"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

// Only counters for interventions withheld in watch mode can open a review.
// Compare counters independently so a reset is not hidden by another counter.
func withheldDelta(before, after policy.Counters) (detail string, reset bool) {
	for _, counter := range []struct {
		name          string
		before, after uint64
	}{
		{"signal", before.MonitorSignal, after.MonitorSignal},
		{"override", before.MonitorOverride, after.MonitorOverride},
		{"notify-enforcer", before.MonitorNotifyEnforcer, after.MonitorNotifyEnforcer},
		{"set", before.MonitorSet, after.MonitorSet},
	} {
		if counter.after < counter.before {
			return "", true
		}
		if counter.after > counter.before && detail == "" {
			detail = fmt.Sprintf("The monitored %s counter rose from %d to %d on the approved policy load. Review its evidence and current mode.", counter.name, counter.before, counter.after)
		}
	}
	return detail, false
}

func (s *Service) CheckProtection(ctx context.Context) error {
	_, err := s.checkProtection(ctx)
	return err
}

func (s *Service) checkProtection(ctx context.Context) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := s.profile(ctx)
	if err != nil {
		return false, err
	}
	if p.State != "armed" && p.State != "review" {
		return false, nil
	}
	_, id := s.connection()
	if id == "" || id != p.Binding.Session {
		return false, s.pauseProtection(ctx, &p, "The live connection changed. Review the current load before arming a new profile.")
	}
	row, err := s.Get(ctx, p.Name)
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	if err != nil {
		return false, s.pauseProtection(ctx, &p, "The live policy could not be verified. Review the load before arming a new profile.")
	}
	if ok, _ := row.CanEnforce(); !ok || row.Copy.Binding != p.Binding {
		return false, s.pauseProtection(ctx, &p, "The approved policy load, mode or attachment changed.")
	}
	detail, reset := withheldDelta(p.Baseline, row.Status.Counters)
	if reset {
		return false, s.pauseProtection(ctx, &p, "The observation counters reset. A fresh baseline needs a new approval.")
	}
	if p.State == "review" || detail == "" {
		return true, nil
	}
	p.State, p.Detail, p.Baseline = "review", detail, row.Status.Counters
	return true, s.keepProfile(ctx, &p, audit.ByOmetsuke(s.clock(), audit.ActProtectionTrigger, p.Name, "", detail))
}

func (s *Service) pauseProtection(ctx context.Context, p *profile, detail string) error {
	p.State, p.Detail = "paused", detail
	return s.keepProfile(ctx, p, audit.ByOmetsuke(s.clock(), audit.ActProtectionPaused, p.Name, "", detail))
}

// RunProtection has a single bounded polling loop only while armed or awaiting review. It reads
// status and records a proposal. Every change to a kernel mode stays in the
// existing operator-confirmed path.
func (s *Service) RunProtection(ctx context.Context) {
	for ctx.Err() == nil {
		read, cancel := context.WithTimeout(ctx, 4*time.Second)
		armed, err := s.checkProtection(read)
		cancel()
		if err != nil && ctx.Err() == nil {
			s.log.Warn("protection: could not check the profile", "err", err)
		}
		var next <-chan time.Time
		if armed || err != nil {
			next = time.After(2 * time.Second)
		}
		select {
		case <-ctx.Done():
			return
		case <-s.profileWake:
		case <-next:
		}
	}
}
