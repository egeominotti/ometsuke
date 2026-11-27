package egress

import (
	"slices"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

type Profile struct {
	Archived bool
	Target   Target
	Rules    []Rule
	// Epoch changes on every intent. Pending contains the durable operation ID.
	Epoch, Pending string
	ObservedSince  *time.Time
}

type Operation struct {
	ID, Fingerprint, Outcome string
	Command                  Command
}

func Coverage(s Status) string {
	switch {
	case s.Mode == "inactive" && !s.IPv4 && !s.IPv6:
		return "inactive"
	case s.Mode == "unknown":
		return "unverified"
	case s.IPv4 && s.IPv6:
		return "complete"
	default:
		return "partial"
	}
}

// Prepare binds a transition to a saved candidate and a verified effective state.
func Prepare(action string, p Profile, current Status, now time.Time) (Command, error) {
	cmd := Command{Action: action, Revision: Revision(p.Rules), Rules: p.Rules}
	covered := Coverage(current) == "complete"
	permits := slices.ContainsFunc(p.Rules, func(r Rule) bool { return r.ExpiresAt == nil || now.Before(*r.ExpiresAt) })
	switch action {
	case "save":
		return cmd, nil
	case "observe":
		if current.Mode == "inactive" || current.Mode == "observe" {
			return cmd, nil
		}
	case "restore":
		cmd.Rules = nil
		cmd.Revision = current.Revision
		if current.Mode == "trial" || current.Mode == "enforced" || current.Mode == "observe" {
			return cmd, nil
		}
	case "trial":
		if p.Target.Enforceable && covered && permits && (current.Mode == "observe" && current.Revision == cmd.Revision || current.Mode == "enforced" && current.Revision != cmd.Revision) {
			return cmd, nil
		}
	case "confirm":
		if p.Target.Enforceable && covered && permits && current.Mode == "trial" && current.Revision == cmd.Revision && cmd.Revision != "" {
			return cmd, nil
		}
	default:
		return Command{}, errs.Invalid("Invalid egress action", "Choose save, observe, trial, confirm or restore.")
	}
	return Command{}, errs.Conflict("The workload is not ready for this change", "Review the current generation, both attachments and the saved revision.")
}

func (c Command) Effective(s Status) bool {
	switch c.Action {
	case "observe":
		return s.Mode == "observe" && s.Revision == c.Revision && s.IPv4 && s.IPv6
	case "trial":
		return s.Mode == "trial" && s.Revision == c.Revision && s.Deadline != nil && s.IPv4 && s.IPv6
	case "confirm":
		return s.Mode == "enforced" && s.Revision == c.Revision && s.IPv4 && s.IPv6
	case "restore":
		return s.Mode == "observe" && (s.IPv4 || s.IPv6)
	}
	return false
}

func (p Profile) Watched() bool { return !p.Archived && (p.Pending != "" || p.ObservedSince != nil) }
