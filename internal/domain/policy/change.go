package policy

import (
	"fmt"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

type Load struct {
	Spec Spec
	Seal audit.Seal
}

func NewLoad(s Spec, problems []Problem, seal audit.Seal) (Load, error) {
	if len(problems) > 0 {
		return Load{}, errs.Invalid("The policy has a problem", problems[0].Message)
	}
	if err := approval(seal); err != nil {
		return Load{}, err
	}
	return Load{Spec: s, Seal: seal}, nil
}

// ModeChange records a checked target, destination and operator's approval.
type ModeChange struct {
	name string
	to   Mode
	seal audit.Seal
}

func (c ModeChange) Name() string     { return c.name }
func (c ModeChange) To() Mode         { return c.to }
func (c ModeChange) Seal() audit.Seal { return c.seal }

func NewModeChange(p Policy, to Mode, seal audit.Seal, confirm string) (ModeChange, error) {
	if confirm != p.Name || confirm == "" {
		return ModeChange{}, errs.Invalid("the name typed does not match", "")
	}
	switch to {
	case Enforce:
		if ok, why := p.CanEnforce(); !ok {
			return ModeChange{}, errs.Conflict("The policy cannot enforce", string(why))
		}
	case Watch:
		if p.Status == nil || p.Status.Mode != Enforce {
			return ModeChange{}, errs.Conflict("it is not enforcing", "")
		}
		if !p.SameLoad() {
			return ModeChange{}, errs.Conflict("Ometsuke cannot verify this policy's load", "The policy may have been loaded outside this connection.")
		}
	default:
		return ModeChange{}, errs.Invalid("Unknown policy mode", string(to))
	}
	if err := approval(seal); err != nil {
		return ModeChange{}, err
	}
	return ModeChange{name: p.Name, to: to, seal: seal}, nil
}

func approval(s audit.Seal) error {
	if s.Verdict != audit.Approved {
		return fmt.Errorf("%w: the policy needs an operator's approval", errs.ErrSealRequired)
	}
	if err := s.Check(); err != nil {
		return fmt.Errorf("%w: %w", errs.ErrSealRequired, err)
	}
	return nil
}
