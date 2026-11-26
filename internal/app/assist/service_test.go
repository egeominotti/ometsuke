package assist_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/assist"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type reader struct {
	brief    port.Brief
	question string
	claims   []casework.Claim
}

func (m *reader) AnswerBrief(_ context.Context, b port.Brief, q string) (casework.Explanation, error) {
	m.brief, m.question = b, q
	return casework.Explanation{Model: "fixture", Claims: m.claims}, nil
}

func observed(t *testing.T, model *reader) (*assist.Service, ledger.EntryID) {
	t.Helper()
	store := porttest.NewStore()
	now := time.Now()
	open := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindKprobe, Exec: "local-process", Hook: "security_file_open", At: now})
	open.ResolvedFileOpen = true
	open.Args = []string{"/private/tenant/database"}
	connect := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindKprobe, Exec: "private-exec", Hook: "tcp_connect", Binary: "/opt/private/customer", At: now.Add(-time.Second)})
	if err := store.Do(t.Context(), func(r port.Repos) error { return porttest.AddEntries(t.Context(), r.Entries(), open, connect) }); err != nil {
		t.Fatal(err)
	}
	return assist.New(store, model, time.Now), open.ID
}

func TestPolicyDraftUsesOnlyTheCitedCandidate(t *testing.T) {
	m := &reader{claims: []casework.Claim{{Text: "Consider the recorded connection.", Refs: []int{2}}}}
	s, id := observed(t, m)
	answer, err := s.Ask(t.Context(), assist.Request{Section: "policies", DraftPolicy: true, Question: "Suggest a watch."})
	if err != nil || answer.Draft == nil || answer.Draft.Path != "/opt/private/customer" || answer.Draft.Activity != "connections" {
		t.Fatalf("draft %+v, err %v", answer.Draft, err)
	}
	m.claims[0].Refs = []int{1}
	answer, err = s.Ask(t.Context(), assist.Request{Section: "policies", DraftPolicy: true, Question: "Suggest a file watch for '/private/tenant/database'."})
	if err != nil || answer.Draft == nil || answer.Draft.Path != "/private/tenant/database" || answer.Draft.Activity != "files" || strings.Contains(m.brief.Document+m.question, "private") {
		t.Fatalf("targeted file watch did not remain local")
	}
	answer, err = s.Ask(t.Context(), assist.Request{Section: "events", Entry: id, Question: "What was recorded? token=ONLY_LOCAL_TEST"})
	if err != nil || answer.Draft != nil || strings.Contains(m.question, "ONLY_LOCAL_TEST") || !strings.Contains(m.brief.Document, "1 of 1") {
		t.Fatalf("incorrect selected entry or unscreened question")
	}
}

func TestAssistantRejectsUnusableCitationsBeforeChoosingAWatch(t *testing.T) {
	for _, tc := range []struct {
		name   string
		claims []casework.Claim
	}{
		{"missing", nil},
		{"uncited", []casework.Claim{{Text: "Unsupported"}}},
		{"unknown", []casework.Claim{{Text: "Outside the evidence", Refs: []int{55}}}},
		{"zero", []casework.Claim{{Text: "Outside the evidence", Refs: []int{0}}}},
		{"no candidate", []casework.Claim{{Text: "Only the overall count", Refs: []int{3}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := observed(t, &reader{claims: tc.claims})
			if answer, err := s.Ask(t.Context(), assist.Request{Section: "policies", DraftPolicy: true, Question: "Suggest a watch."}); !errors.Is(err, errs.ErrUnavailable) || answer.Draft != nil {
				t.Fatalf("draft %v, error %v", answer.Draft, err)
			}
		})
	}
}

func TestEmptySectionsCiteConsoleGuidanceAndIdentifyMissingObservations(t *testing.T) {
	for _, section := range []string{"overview", "events", "tree", "policies", "graphs", "health", "decisions", "audit", "settings", "providers", "onboarding", "navigation"} {
		t.Run(section, func(t *testing.T) {
			m := &reader{claims: []casework.Claim{{Text: "See console guidance.", Refs: []int{1}}}}
			s := assist.New(porttest.NewStore(), m, time.Now)
			out, err := s.Ask(t.Context(), assist.Request{Section: section, Question: "How do I use this page?"})
			if err != nil || !strings.Contains(m.brief.Document, "Console guide") || len(out.Sources) == 0 || out.Draft != nil {
				t.Fatalf("guidance unavailable: %v", err)
			}
			switch section {
			case "overview", "events", "tree", "policies", "graphs", "health":
				if !strings.Contains(m.brief.Document, "No recorded") {
					t.Fatal("empty evidence was not distinguished from guidance")
				}
			}
		})
	}
}

func TestAnUnknownQuotedPathCannotMatchAnObservedPrefix(t *testing.T) {
	m := &reader{claims: []casework.Claim{{Text: "Use the recorded observation.", Refs: []int{1}}}}
	s, _ := observed(t, m)
	_, err := s.Ask(t.Context(), assist.Request{Section: "policies", Question: "Watch '/private/tenant/database unsampled' files.", DraftPolicy: true})
	if !errors.Is(err, errs.ErrConflict) || m.question != "" {
		t.Fatalf("unobserved path was passed to the provider: %v", err)
	}
}

func TestSelectedEventFactsDescribeTheKnownOperationAndSeverity(t *testing.T) {
	m := &reader{claims: []casework.Claim{{Text: "A file-open probe was recorded.", Refs: []int{1}}}}
	s, id := observed(t, m)
	_, err := s.Ask(t.Context(), assist.Request{Section: "events", Entry: id, Question: "Which operation was recorded?"})
	if err != nil || !strings.Contains(m.brief.Document, "file-open") || !strings.Contains(m.brief.Document, "severity") {
		t.Fatalf("selected event did not describe its operation or severity")
	}
}
