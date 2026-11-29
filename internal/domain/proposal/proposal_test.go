package proposal_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/proposal"
)

func TestPolicyDraftAndRecommendationCheck(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	draft := proposal.PolicyDraft{
		Name:      "ometsuke-case-1-watch",
		AgentName: "triage-agent",
		YAML:      "apiVersion: cilium.io/v1alpha1\nkind: TracingPolicy\n",
		Reason:    "Watch suspicious binary in monitor mode",
		CreatedAt: now,
	}
	if err := draft.Check(); err != nil {
		t.Fatalf("valid draft failed: %v", err)
	}
	badDraft := draft
	badDraft.Name = "INVALID_NAME"
	if err := badDraft.Check(); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("expected ErrInvalid for bad name, got %v", err)
	}

	rec := proposal.CaseRecommendation{
		CaseID:    7,
		AgentName: "triage-agent",
		Verdict:   proposal.VerdictReview,
		Summary:   "Binary ran from /tmp and opened an external socket.",
		CreatedAt: now,
	}
	if err := rec.Check(); err != nil {
		t.Fatalf("valid recommendation failed: %v", err)
	}
	badRec := rec
	badRec.Verdict = "enforce"
	if err := badRec.Check(); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("expected ErrInvalid for bad verdict, got %v", err)
	}
}

func TestWatchPolicyYAML(t *testing.T) {
	connYAML, err := proposal.WatchPolicyYAML("ometsuke-case-1-watch", "connections", "/tmp/payload")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"policy-mode", "value: monitor", "call: tcp_connect", "syscall: false", `values: ["/tmp/payload"]`, "action: Post"} {
		if !strings.Contains(connYAML, want) {
			t.Errorf("connections YAML missing %q:\n%s", want, connYAML)
		}
	}

	fileYAML, err := proposal.WatchPolicyYAML("ometsuke-case-2-watch", "files", "/etc/shadow")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"call: security_file_open", "syscall: false", `values: ["/etc/shadow"]`, "action: Post"} {
		if !strings.Contains(fileYAML, want) {
			t.Errorf("files YAML missing %q:\n%s", want, fileYAML)
		}
	}

	if _, err := proposal.WatchPolicyYAML("ometsuke-case-3-watch", "connections", "relative/path"); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("expected ErrInvalid for relative path, got %v", err)
	}
}
