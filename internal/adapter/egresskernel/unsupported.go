//go:build !linux

package egresskernel

import (
	"context"
	"errors"

	"github.com/egeominotti/ometsuke/internal/domain/egress"
)

var errUnsupported = errors.New("workload egress requires Linux cgroup v2")

func (*Kernel) Status(context.Context, egress.Target) (egress.Status, error) {
	return egress.Status{}, errUnsupported
}
func (*Kernel) Apply(context.Context, egress.Target, egress.Command) (egress.Status, error) {
	return egress.Status{}, errUnsupported
}
func (*Kernel) Drain(context.Context, egress.Target) ([]egress.Attempt, uint64, error) {
	return nil, 0, errUnsupported
}
func (*Kernel) Recover(context.Context, string, string) error { return errUnsupported }
func (*Kernel) Prepare(context.Context, string) error         { return errUnsupported }

func (*Kernel) Retire(context.Context, egress.Target) error { return errUnsupported }

func (*Kernel) Reconcile(context.Context, egress.Target) (egress.Status, error) {
	return egress.Status{}, errUnsupported
}
func (*Kernel) RecoverStatus(context.Context, string, string) (egress.Status, error) {
	return egress.Status{}, errUnsupported
}
