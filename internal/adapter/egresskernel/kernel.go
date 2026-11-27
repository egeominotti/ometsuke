// Package egresskernel owns generation-scoped cgroup connect hooks and their pins.
package egresskernel

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/domain/egress"
)

type Kernel struct {
	owner string
	// Verify resolves the workload again while holding the same host lock as
	// unit pre-start and offline recovery. It is required for host activation.
	Verify func(context.Context, egress.Target) error
	// Resolve supplies authoritative replacement or disappearance evidence for retirement.
	Resolve func(context.Context, string) (egress.Target, error)
}

func New(owner string) *Kernel { return &Kernel{owner: owner} }
