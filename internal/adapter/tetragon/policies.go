package tetragon

import (
	"context"
	"fmt"
	"time"

	api "github.com/cilium/tetragon/api/v1/tetragon"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

const policyTimeout = 10 * time.Second

func (c *Client) Policies(ctx context.Context) ([]policy.Status, error) {
	ctx, cancel := context.WithTimeout(ctx, policyTimeout)
	defer cancel()
	list, err := c.api.ListTracingPolicies(ctx, &api.ListTracingPoliciesRequest{})
	if err != nil {
		return nil, c.policyError("", err)
	}
	out := make([]policy.Status, 0, len(list.GetPolicies()))
	for _, item := range list.GetPolicies() {
		out = append(out, policyStatus(item))
	}
	return out, nil
}

func (c *Client) AddPolicy(ctx context.Context, text string) error {
	ctx, cancel := context.WithTimeout(ctx, policyTimeout)
	defer cancel()
	_, err := c.api.AddTracingPolicy(ctx, &api.AddTracingPolicyRequest{Yaml: text})
	return c.policyError("", err)
}

func (c *Client) DeletePolicy(ctx context.Context, name string) error {
	ctx, cancel := context.WithTimeout(ctx, policyTimeout)
	defer cancel()
	_, err := c.api.DeleteTracingPolicy(ctx, &api.DeleteTracingPolicyRequest{Name: name})
	return c.policyError(name, err)
}
func (c *Client) SetPolicyMode(ctx context.Context, name string, mode policy.Mode) error {
	var target api.TracingPolicyMode
	switch mode {
	case policy.Watch:
		target = api.TracingPolicyMode_TP_MODE_MONITOR
	case policy.Enforce:
		target = api.TracingPolicyMode_TP_MODE_ENFORCE
	default:
		return fmt.Errorf("%w: invalid policy mode %q", errs.ErrInvalid, mode)
	}
	ctx, cancel := context.WithTimeout(ctx, policyTimeout)
	defer cancel()
	_, err := c.api.ConfigureTracingPolicy(ctx, &api.ConfigureTracingPolicyRequest{Name: name, Mode: &target})
	return c.policyError(name, err)
}

func (c *Client) policyError(name string, err error) error {
	if err == nil {
		return nil
	}
	if c.closed.Load() {
		return closedError()
	}
	s := status.Convert(err)
	message := s.Message()
	if name != "" && (s.Code() == codes.NotFound || s.Code() == codes.Unknown && message == "tracing policy {"+name+"  grpc} does not exist") {
		return fmt.Errorf("%w: policy %q", errs.ErrNotFound, name)
	}
	chars := 0
	for pos := range message {
		if chars == 200 {
			message = message[:pos]
			break
		}
		chars++
	}
	return errs.Unavailable("Tetragon refused the policy", message)
}
