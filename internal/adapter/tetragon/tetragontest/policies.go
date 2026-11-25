package tetragontest

import (
	"context"

	"github.com/cilium/tetragon/api/v1/tetragon"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// errPolicies answers the policy calls, which the fake does not serve yet.
var errPolicies = status.Error(codes.Unimplemented, "tetragontest: policies are not served yet")

func (service) AddTracingPolicy(context.Context, *tetragon.AddTracingPolicyRequest) (*tetragon.AddTracingPolicyResponse, error) {
	return nil, errPolicies
}

func (service) DeleteTracingPolicy(context.Context, *tetragon.DeleteTracingPolicyRequest) (*tetragon.DeleteTracingPolicyResponse, error) {
	return nil, errPolicies
}

func (service) ListTracingPolicies(context.Context, *tetragon.ListTracingPoliciesRequest) (*tetragon.ListTracingPoliciesResponse, error) {
	return nil, errPolicies
}

func (service) ConfigureTracingPolicy(context.Context, *tetragon.ConfigureTracingPolicyRequest) (*tetragon.ConfigureTracingPolicyResponse, error) {
	return nil, errPolicies
}
