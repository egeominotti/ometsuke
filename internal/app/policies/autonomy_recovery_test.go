package policies_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/assist"
	"github.com/egeominotti/ometsuke/internal/app/policies"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/health"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

type interruptCommit struct {
	port.UnitOfWork
	remaining int
}

func (s *interruptCommit) Do(ctx context.Context, f func(port.Repos) error) error {
	if s.remaining > 0 {
		s.remaining--
		if s.remaining == 0 {
			return errors.New("injected write failure")
		}
	}
	return s.UnitOfWork.Do(ctx, f)
}
func TestDelegationRecoversInterruptedStoreWithoutRepeatingAnUncertainAdd(t *testing.T) {
	for _, step := range []int{1, 2} {
		r := auto(t)
		store := &interruptCommit{UnitOfWork: r.store}
		r.service = policies.New(func() (port.Agent, error) { return r.agent, nil }, templateSchema{}, store, func() time.Time { return r.clock }, policies.Options{Operator: "Ada", Connection: func() health.Connection { return r.conn }}, nil)
		r.controller = policies.NewAutonomy(r.service, r.feed, func(context.Context) (assist.AutonomousAssessment, error) {
			if step == 1 {
				store.remaining = 1
			}
			return assist.AutonomousAssessment{Approved: true}, nil
		})
		v := r.selectProgram(t)
		r.fake.SetCounters(v.MonitorPolicy, policy.Counters{MonitorOverride: 1})
		if step == 1 {
			if err := r.controller.Check(t.Context()); err == nil {
				t.Fatal("assessment write failure not injected")
			}
		} else {
			v = r.check(t)
			store.remaining = 2
			if _, err := r.controller.Change(t.Context(), approvalFor(v, 0)); err == nil {
				t.Fatal("approval readback write failure not injected")
			}
		}
		v = r.check(t)
		switch step {
		case 1:
			if v.Targets[0].State != "proving" {
				t.Fatalf("lost model reservation did not recover: %+v", v)
			}
		case 2:
			if v.Targets[0].State != "paused" || v.EnforcementPolicy == "" {
				t.Fatalf("uncertain Add was not exposed: %+v", v)
			}
			r.check(t)
			rows, _ := r.agent.Policies(t.Context())
			if len(slices.DeleteFunc(rows, func(s policy.Status) bool { return s.Mode != policy.Enforce })) != 1 {
				t.Fatal("uncertain enforcement changed or duplicated")
			}
		}
	}
}
