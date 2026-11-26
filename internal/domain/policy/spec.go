package policy

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// MaxTextBytes bounds a policy read from either an operator or the import directory.
const MaxTextBytes = 256 << 10

var validName = regexp.MustCompile(`^[a-z0-9]([a-z0-9.-]{0,61}[a-z0-9])?$`)

// ValidName reports whether Ometsuke can keep and address a policy by this name.
func ValidName(name string) bool { return validName.MatchString(name) }

var dnsLabel = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)

// LookupName accepts a loaded policy's DNS-subdomain name, including those
// authored outside Ometsuke. New managed copies retain their shorter limit.
func LookupName(name string) bool {
	if len(name) > 253 {
		return false
	}
	for label := range strings.SplitSeq(name, ".") {
		if len(label) > 63 || !dnsLabel.MatchString(label) {
			return false
		}
	}
	return true
}

type HookDecl struct{ Section, Call string }
type Spec struct {
	DeclaredMode            Mode
	Name, Text, Description string
	Hooks                   []HookDecl
	Actions                 []string
	Lines                   int
}
type Problem struct{ Path, Message string }

func (s Spec) Enforces() bool {
	return slices.ContainsFunc(s.Actions, func(a string) bool {
		switch a {
		case "Sigkill", "Signal", "Override", "NotifyEnforcer", "Set":
			return true
		}
		return false
	})
}

// Describe is the fallback when the operator supplied no description.
func Describe(s Spec) string {
	calls := make([]string, 0, min(len(s.Hooks), 3))
	for _, hook := range s.Hooks[:min(3, len(s.Hooks))] {
		calls = append(calls, hook.Call)
	}
	on := strings.Join(calls, ", ")
	if len(calls) == 0 {
		on = "the configured hooks"
	}
	if extra := len(s.Hooks) - len(calls); extra > 0 {
		on += ", and " + strconv.Itoa(extra) + " more"
	}
	if !s.Enforces() {
		return "Records " + on + "."
	}
	verb := "Acts"
	kills, refuses := slices.Contains(s.Actions, "Sigkill"), slices.Contains(s.Actions, "Override")
	switch {
	case kills && refuses:
		verb = "Kills the process and refuses the operation"
	case kills:
		verb = "Kills the process"
	case refuses:
		verb = "Refuses the operation"
	}
	return verb + " on " + on + ", in enforce mode."
}
