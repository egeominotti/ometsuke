package tetragon_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/tetragon"
	"github.com/egeominotti/ometsuke/internal/adapter/tetragon/tetragontest"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
	"github.com/egeominotti/ometsuke/internal/integration/policytest"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestPolicyGateway(t *testing.T) {
	schema, lab := policytest.Fixtures(t, "../../../testdata/policies")
	s := tetragontest.Start(t, tetragontest.Options{PolicySchema: schema})
	a := dial(t, s, tetragon.Dialer{})
	porttest.RunFakePolicyGatewayContract(t, a, lab)
}

func TestPolicyRefusalIsBoundedAndSpecific(t *testing.T) {
	s := tetragontest.Start(t, tetragontest.Options{})
	a := dial(t, s, tetragon.Dialer{})
	for _, message := range []string{"function not found", strings.Repeat("é", 201)} {
		s.FailNext("AddTracingPolicy", status.Error(codes.Internal, message))
		err := a.AddPolicy(t.Context(), "x")
		title, detail, _ := errs.Words(err)
		want := []rune(message)
		if !errors.Is(err, errs.ErrUnavailable) || title != "Tetragon refused the policy" || detail != string(want[:min(200, len(want))]) {
			t.Errorf("refusal: %v", err)
		}
	}
	s.FailNext("ConfigureTracingPolicy", status.Error(codes.Unknown, "tracing policy {another  grpc} does not exist"))
	if err := a.SetPolicyMode(t.Context(), "p", policy.WatchOnly); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("watch-only: %v", err)
	}
	if err := a.SetPolicyMode(t.Context(), "p", policy.Watch); !errors.Is(err, errs.ErrUnavailable) {
		t.Errorf("unrelated error misclassified or invalid mode sent a call: %v", err)
	}
}

func TestPolicyCallHonoursCallerDeadline(t *testing.T) {
	s := tetragontest.Start(t, tetragontest.Options{})
	a := dial(t, s, tetragon.Dialer{})
	release := make(chan struct{})
	defer close(release)
	s.HoldNext("ListTracingPolicies", release)
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	if _, err := a.Policies(ctx); !errors.Is(err, errs.ErrUnavailable) || ctx.Err() != context.DeadlineExceeded {
		t.Fatalf("held call: %v, context: %v", err, ctx.Err())
	}
}
func TestPolicyCountersAndPartialHookReachClient(t *testing.T) {
	schema, lab := policytest.Fixtures(t, "../../../testdata/policies")
	s := tetragontest.Start(t, tetragontest.Options{PolicySchema: schema})
	a := dial(t, s, tetragon.Dialer{})
	if err := a.AddPolicy(t.Context(), lab.Watch); err != nil {
		t.Fatal(err)
	}
	want := policy.Counters{Post: 13, MonitorSignal: 4, Signal: 2, NoPost: 7}
	s.SetCounters(porttest.LabWatch, want)
	s.SetHook(porttest.LabWatch, 0, policy.HookNotFound)
	rows, err := a.Policies(t.Context())
	if err != nil || len(rows) != 1 || rows[0].Counters != want || rows[0].State != policy.PartlyEnabled || len(rows[0].Hooks) != 1 || rows[0].Hooks[0].State != policy.HookNotFound {
		t.Fatalf("policies = %+v, %v", rows, err)
	}
}
