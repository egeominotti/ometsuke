// Package casework owns the cases raised by decision graphs. A seal
// records a person's judgment and has no effect on a process or container.
package casework

import (
	"cmp"
	"fmt"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"strconv"
	"time"
)

type State string

const (
	Waiting State = "waiting"
	Sealed  State = "sealed"
)

type Case struct {
	ID            int
	Graph         string
	Revision      int
	OpenedAt      time.Time
	Entry         ledger.EntryID
	Process       ledger.ExecID
	PID           uint32
	Container     ledger.ContainerID
	ContainerName string
	Node          string
	Propose       string
	Route         decision.Route
	Evidence      []ledger.EntryID
	Also          int
	State         State
	Seal          *audit.Seal
	ReasonDraft   string
}

func (c Case) Opened(at time.Time) audit.Record {
	reason := fmt.Sprintf("Route confidence %.2f", c.Route.Confidence())
	for _, h := range c.Route.Hops {
		if h.Answer == decision.Uncertain {
			reason = "Uncertain: the judge was not sure"
			if h.Judgment != nil && h.Judgment.Why != "" {
				reason = "Uncertain: " + h.Judgment.Why
			}
			break
		}
	}
	return audit.ByOmetsuke(at, audit.ActCaseOpen, strconv.Itoa(c.ID), audit.CaseDetail(c.Graph, c.Revision), reason)
}

// Proposal returns what a person is asked to decide and the target that
// the audit log records.
func (c Case) Proposal() (words, target string) {
	container := cmp.Or(c.ContainerName, string(c.Container))
	switch c.Propose {
	case decision.ProposeIsolate:
		return "Isolate " + container, container
	case decision.ProposeFreeze:
		target = fmt.Sprintf("pid %d", c.PID)
		return "Freeze " + target, target
	case decision.ProposeKill:
		target = fmt.Sprintf("pid %d", c.PID)
		return "Kill " + target, target
	default:
		return "Keep observing", container
	}
}

func (c *Case) SealWith(s audit.Seal) (audit.Record, error) {
	if c.State != Waiting {
		return audit.Record{}, errs.Conflict("This case is already sealed.", "Read the case to see the decision.")
	}
	if s.By.Kind != audit.KindOperator || s.Verdict == audit.Machine {
		return audit.Record{}, errs.ErrSealRequired
	}
	words, target := c.Proposal()
	r := audit.Sealed(s, audit.ActCaseSeal, target, words)
	if err := r.Check(); err != nil {
		return audit.Record{}, err
	}
	c.State, c.Seal = Sealed, &s
	return r, nil
}
