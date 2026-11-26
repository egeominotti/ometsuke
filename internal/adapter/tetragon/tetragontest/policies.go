package tetragontest

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	api "github.com/cilium/tetragon/api/v1/tetragon"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

func (s *Server) FailNext(method string, err error)          { s.policies.FailNext(method, err) }
func (s *Server) SetCounters(name string, c policy.Counters) { s.policies.SetCounters(name, c) }
func (s *Server) SetHook(name string, index int, state policy.HookState) {
	s.policies.SetHook(name, index, state)
}

// HoldNext makes the next named RPC wait for release or the caller's deadline.
func (s *Server) HoldNext(method string, release <-chan struct{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.holds[method] = release
}
func (s *Server) waitPolicy(ctx context.Context, method string) error {
	s.mu.Lock()
	release := s.holds[method]
	delete(s.holds, method)
	s.mu.Unlock()
	if release != nil {
		select {
		case <-ctx.Done():
			return status.FromContextError(ctx.Err()).Err()
		case <-release:
		}
	}
	return nil
}

func wirePolicyError(name string, err error) error {
	if err == nil {
		return nil
	}
	if _, ok := status.FromError(err); ok {
		return err
	}
	if errors.Is(err, errs.ErrNotFound) {
		return status.Error(codes.Unknown, "tracing policy {"+name+"  grpc} does not exist")
	}
	if _, detail, ok := errs.Words(err); ok {
		return status.Error(codes.Unknown, detail)
	}
	return status.Error(codes.Unknown, err.Error())
}

func (v service) AddTracingPolicy(ctx context.Context, r *api.AddTracingPolicyRequest) (*api.AddTracingPolicyResponse, error) {
	if err := v.s.waitPolicy(ctx, "AddTracingPolicy"); err != nil {
		return nil, err
	}
	if r.GetDomain() != "" {
		return nil, status.Error(codes.InvalidArgument, "expected the default domain")
	}
	if err := v.s.policies.AddPolicy(ctx, r.GetYaml()); err != nil {
		return nil, wirePolicyError("", err)
	}
	return &api.AddTracingPolicyResponse{}, nil
}
func (v service) DeleteTracingPolicy(ctx context.Context, r *api.DeleteTracingPolicyRequest) (*api.DeleteTracingPolicyResponse, error) {
	if err := v.s.waitPolicy(ctx, "DeleteTracingPolicy"); err != nil {
		return nil, err
	}
	if r.GetNamespace() != "" || r.GetDomain() != "" {
		return nil, status.Error(codes.InvalidArgument, "expected the default namespace and domain")
	}
	if err := v.s.policies.DeletePolicy(ctx, r.GetName()); err != nil {
		return nil, wirePolicyError(r.GetName(), err)
	}
	return &api.DeleteTracingPolicyResponse{}, nil
}
func (v service) ListTracingPolicies(ctx context.Context, r *api.ListTracingPoliciesRequest) (*api.ListTracingPoliciesResponse, error) {
	if err := v.s.waitPolicy(ctx, "ListTracingPolicies"); err != nil {
		return nil, err
	}
	rows, err := v.s.policies.Policies(ctx)
	if err != nil {
		return nil, wirePolicyError("", err)
	}
	list := &api.ListTracingPoliciesResponse{}
	for _, row := range rows {
		if r.GetDomain() == "" || r.GetDomain() == row.Domain {
			list.Policies = append(list.Policies, wireStatus(row))
		}
	}
	return list, nil
}
func (v service) ConfigureTracingPolicy(ctx context.Context, r *api.ConfigureTracingPolicyRequest) (*api.ConfigureTracingPolicyResponse, error) {
	if err := v.s.waitPolicy(ctx, "ConfigureTracingPolicy"); err != nil {
		return nil, err
	}
	if r.Enable != nil || r.Mode == nil || r.GetDomain() != "" || r.GetNamespace() != "" {
		return nil, status.Error(codes.InvalidArgument, "expected a mode change only")
	}
	var m policy.Mode
	switch r.GetMode() {
	case api.TracingPolicyMode_TP_MODE_ENFORCE:
		m = policy.Enforce
	case api.TracingPolicyMode_TP_MODE_MONITOR:
		m = policy.Watch
	default:
		return nil, status.Error(codes.InvalidArgument, "unsupported mode")
	}
	if err := v.s.policies.SetPolicyMode(ctx, r.GetName(), m); err != nil {
		return nil, wirePolicyError(r.GetName(), err)
	}
	return &api.ConfigureTracingPolicyResponse{}, nil
}

// preloadPolicies reads regular YAML fixtures in directory order. Every
// fixture is validated before the fake's socket is opened.
func (s *Server) preloadPolicies(ctx context.Context, o Options) error {
	if o.PoliciesDir == "" {
		return nil
	}
	if o.PolicySchema == nil {
		return errors.New("preloading policies requires a policy schema")
	}
	files, err := os.ReadDir(o.PoliciesDir)
	if err != nil {
		return err
	}
	for _, f := range files {
		ext := filepath.Ext(f.Name())
		if !f.Type().IsRegular() || (ext != ".yaml" && ext != ".yml") {
			continue
		}
		path := filepath.Join(o.PoliciesDir, f.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		text, err := o.PolicySchema.InWatch(string(data))
		if err == nil {
			err = s.policies.AddPolicy(ctx, text)
		}
		if err != nil {
			return fmt.Errorf("preload %s: %w", path, err)
		}
	}
	return nil
}
