// Package action defines operator-sealed response actions on processes and containers (E-7).
// No action may be constructed or executed without an approved human audit.Seal.
package action

import (
	"fmt"
	"math"
	"regexp"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// Kind names a bounded response operation.
type Kind string

const (
	KindKillProcess      Kind = "kill-process"
	KindFreezeProcess    Kind = "freeze-process"
	KindPauseContainer   Kind = "pause-container"
	KindIsolateContainer Kind = "isolate-container"
)

var containerIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{12,64}$`)

// Request describes a single sealed response action.
type Request struct {
	CaseID      string
	Kind        Kind
	PID         uint32
	ContainerID ledger.ContainerID
	Seal        audit.Seal
}

// Outcome records the result of executing a sealed action.
type Outcome struct {
	ExecutedAt time.Time `json:"executed_at"`
	Kind       Kind      `json:"kind"`
	Target     string    `json:"target"`
	Success    bool      `json:"success"`
	Detail     string    `json:"detail"`
}

// Check verifies that the request carries an approved human seal and a valid target.
func (r Request) Check() error {
	if err := r.Seal.Check(); err != nil {
		return err
	}
	if r.Seal.Verdict != audit.Approved {
		return fmt.Errorf("%w: only an approved seal may execute a response action", errs.ErrSealRequired)
	}
	switch r.Kind {
	case KindKillProcess, KindFreezeProcess:
		if r.PID <= 1 || r.PID > math.MaxInt32 {
			return errs.Invalid("Invalid PID", "PID must be between 2 and 2147483647 (signed pid_t range).")
		}
	case KindPauseContainer, KindIsolateContainer:
		if !containerIDPattern.MatchString(string(r.ContainerID)) {
			return errs.Invalid("Invalid container ID", "Container actions require a 12 to 64 hex-character container ID.")
		}
	default:
		return errs.Invalid("Unknown action kind", fmt.Sprintf("Action %q is not supported.", r.Kind))
	}
	return nil
}
