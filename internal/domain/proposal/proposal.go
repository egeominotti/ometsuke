// Package proposal defines non-enforcing policy drafts and case recommendations
// submitted by MCP agents or derived deterministically from case evidence.
package proposal

import (
	"fmt"
	"path"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

// MaxAgentName bounds an agent identifier stored on proposals.
const MaxAgentName = 80

// PolicyDraft is an unproven TracingPolicy submitted by an agent for human review.
// It is stored separately from kept policies and is never loaded automatically.
type PolicyDraft struct {
	Name      string
	AgentName string
	YAML      string
	Reason    string
	CreatedAt time.Time
}

// Check validates a PolicyDraft before persistence.
func (d PolicyDraft) Check() error {
	if !policy.ValidName(d.Name) {
		return errs.Invalid("Invalid policy name", fmt.Sprintf("Policy name %q must be a valid DNS label.", d.Name))
	}
	if err := checkAgentName(d.AgentName); err != nil {
		return err
	}
	if strings.TrimSpace(d.YAML) == "" || len(d.YAML) > policy.MaxTextBytes {
		return errs.Invalid("Invalid policy YAML", "The policy text must be non-empty and at most 256 KiB.")
	}
	reason := strings.TrimSpace(d.Reason)
	if reason == "" || utf8.RuneCountInString(reason) > audit.MaxReason {
		return errs.Invalid("Invalid reason", fmt.Sprintf("A reason must be 1 to %d characters.", audit.MaxReason))
	}
	if d.CreatedAt.IsZero() {
		return errs.Invalid("Missing timestamp", "A proposal requires a timestamp.")
	}
	return nil
}

// Verdict is what an agent recommends a human operator consider for a case.
// It never seals the case.
type Verdict string

const (
	VerdictApproved Verdict = "approved"
	VerdictRejected Verdict = "rejected"
	VerdictReview   Verdict = "review"
)

// CaseRecommendation records an agent's non-binding advice on an open case.
type CaseRecommendation struct {
	ID        int64
	CaseID    int
	AgentName string
	Verdict   Verdict
	Summary   string
	CreatedAt time.Time
}

// Check validates a CaseRecommendation before persistence.
func (r CaseRecommendation) Check() error {
	if r.CaseID < 1 {
		return errs.Invalid("Invalid case ID", "Case ID must be positive.")
	}
	if err := checkAgentName(r.AgentName); err != nil {
		return err
	}
	switch r.Verdict {
	case VerdictApproved, VerdictRejected, VerdictReview:
	default:
		return errs.Invalid("Invalid verdict", fmt.Sprintf("Recommendation verdict %q must be approved, rejected, or review.", r.Verdict))
	}
	summary := strings.TrimSpace(r.Summary)
	if summary == "" || utf8.RuneCountInString(summary) > audit.MaxReason {
		return errs.Invalid("Invalid summary", fmt.Sprintf("A recommendation summary must be 1 to %d characters.", audit.MaxReason))
	}
	if r.CreatedAt.IsZero() {
		return errs.Invalid("Missing timestamp", "A recommendation requires a timestamp.")
	}
	return nil
}

func checkAgentName(name string) error {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" || utf8.RuneCountInString(trimmed) > MaxAgentName {
		return errs.Invalid("Invalid agent name", fmt.Sprintf("Agent name must be 1 to %d characters.", MaxAgentName))
	}
	return nil
}

// WatchPolicyYAML constructs a monitor-first, standalone-safe TracingPolicy YAML
// targeting either exact binary TCP connections ("connections") or exact file
// opens ("files"). The result is always unproven until loaded on Linux.
func WatchPolicyYAML(name, activity, target string) (string, error) {
	if !policy.ValidName(name) {
		return "", errs.Invalid("Invalid policy name", fmt.Sprintf("Policy name %q is not valid.", name))
	}
	maxBytes := 255
	if activity == "files" {
		maxBytes = 4096
	} else if activity != "connections" {
		return "", errs.Invalid("Invalid watch activity", fmt.Sprintf("Unsupported watch activity %q.", activity))
	}
	if !validTargetPath(target, maxBytes) {
		return "", errs.Invalid("Invalid watch target", "Target must be a clean absolute printable path within Tetragon's selector byte limit.")
	}
	quotedTarget := strconv.Quote(target)
	if activity == "files" {
		return fmt.Sprintf(`apiVersion: cilium.io/v1alpha1
kind: TracingPolicy
metadata:
  name: %s
spec:
  options:
    - name: policy-mode
      value: monitor
  kprobes:
    - call: security_file_open
      syscall: false
      args:
        - index: 0
          type: file
      selectors:
        - matchArgs:
            - index: 0
              operator: Equal
              values: [%s]
          matchActions:
            - action: Post
`, name, quotedTarget), nil
	}
	return fmt.Sprintf(`apiVersion: cilium.io/v1alpha1
kind: TracingPolicy
metadata:
  name: %s
spec:
  options:
    - name: policy-mode
      value: monitor
  kprobes:
    - call: tcp_connect
      syscall: false
      args:
        - index: 0
          type: sock
      selectors:
        - matchBinaries:
            - operator: In
              values: [%s]
          matchActions:
            - action: Post
`, name, quotedTarget), nil
}

func validTargetPath(target string, maxBytes int) bool {
	return path.IsAbs(target) && target != "/" && path.Clean(target) == target &&
		len(target) <= maxBytes && utf8.ValidString(target) &&
		!strings.ContainsFunc(target, func(r rune) bool { return !unicode.IsPrint(r) })
}
