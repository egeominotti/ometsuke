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
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

func TestSectionRepliesContainOnlyApprovedLocalFields(t *testing.T) {
	store := porttest.NewStore()
	now := time.Now()
	const private = "tenant-private"
	if err := store.Do(t.Context(), func(r port.Repos) error {
		if _, err := r.Cases().Add(t.Context(), casework.Case{State: casework.Waiting, Graph: private, ReasonDraft: private, Container: private, OpenedAt: now, Evidence: []ledger.EntryID{private}}); err != nil {
			return err
		}
		_, err := r.Audit().Append(t.Context(), audit.ProviderChange(now, private, private))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	m := &reader{claims: []casework.Claim{{Text: "See local source.", Refs: []int{1}}}}
	s := assist.NewLive(store, m, time.Now, assist.Runtime{
		Connection: func() health.ConnState { return health.ConnReconnecting },
		Providers: func() assist.ProviderState {
			return assist.ProviderState{ModelEnabled: true, Judge: "jev", JevReady: true, BudgetMicros: 3250000}
		},
		Policy: func(_ context.Context, name string) (policy.Policy, error) {
			if name != private {
				t.Fatal("wrong policy requested")
			}
			return policy.Policy{Name: private, Copy: &policy.Copy{Spec: policy.Spec{Name: private, Text: private, Description: private}}, Status: &policy.Status{Name: private, Namespace: private, Error: private, Mode: policy.Watch, State: policy.Enabled}}, nil
		},
	})
	for _, tc := range []struct {
		q    assist.Request
		want []string
	}{
		{assist.Request{Section: "audit", Question: "What verdicts were recorded?"}, []string{"1 were approved", "0 were rejected"}},
		{assist.Request{Section: "decisions", Topic: "case-detail", CaseID: "0001", Question: "What happened in case 0001?"}, []string{"1 referenced evidence", "waiting"}},
		{assist.Request{Section: "policies", Topic: "policy-detail", PolicyName: private, Question: "Describe " + private}, []string{"state of the selected policy is enabled", "mode of the selected policy is watch"}},
		{assist.Request{Section: "settings", Topic: "provider-setup", Question: "Where do I configure the model?"}, []string{"enabled", "USD 3.25", "jev", "reconnecting"}},
		{assist.Request{Section: "onboarding", Topic: "install", Question: "How do I connect?"}, []string{"reconnecting", "installation"}},
	} {
		out, err := s.Ask(t.Context(), tc.q)
		if err != nil || len(out.Claims) == 0 || out.Draft != nil {
			t.Fatalf("%s: %v", tc.q.Section, err)
		}
		wire := m.brief.Proposal + m.brief.Document + m.question
		if strings.Contains(wire, private) || strings.Contains(wire, "0001") {
			t.Fatalf("%s sent a local identifier to the model", tc.q.Section)
		}
		for _, want := range tc.want {
			if !strings.Contains(wire, want) {
				t.Errorf("%s missing %q", tc.q.Section, want)
			}
		}
		if !strings.Contains(m.brief.Document, "Console guide") {
			t.Errorf("%s omitted first-party guidance", tc.q.Section)
		}
	}
}

func TestCrossSectionAndUnknownSelectionsNeverReachTheModel(t *testing.T) {
	m := &reader{}
	s := assist.New(porttest.NewStore(), m, time.Now)
	for _, q := range []assist.Request{
		{Section: "audit", CaseID: "0001"}, {Section: "decisions", CaseID: "1"}, {Section: "events", Topic: "install"},
		{Section: "settings", PolicyName: "local-only"}, {Section: "policies", PolicyName: "../wrong"}, {Section: "providers", GraphStep: "local"},
		{Section: "overview", SignalID: "anything"}, {Section: "policies", SignalID: "example"}, {Section: "threats", SignalID: "invalid id"},
	} {
		q.Question = "How do I use this view?"
		if _, err := s.Ask(t.Context(), q); !errors.Is(err, errs.ErrInvalid) || m.question != "" {
			t.Errorf("invalid %s selection: %v", q.Section, err)
		}
	}
}

func TestSignalDraftRejectsRawPathsBeforeSendingAQuestion(t *testing.T) {
	m := &reader{}
	s := assist.New(porttest.NewStore(), m, time.Now)
	_, err := s.Ask(t.Context(), assist.Request{Section: "policies", DraftPolicy: true, SignalID: "signal1", Question: "Watch /tmp/tenant-private"})
	if !errors.Is(err, errs.ErrInvalid) || m.question != "" {
		t.Fatal("signal watch forwarded a raw path")
	}
}

func TestOfflinePolicyHelpDistinguishesAKeptCopyFromCurrentMode(t *testing.T) {
	store := porttest.NewStore()
	if err := store.Do(t.Context(), func(r port.Repos) error {
		return r.Policies().Put(t.Context(), policy.Copy{Spec: policy.Spec{Name: "tenant-policy", Text: "hidden YAML"}})
	}); err != nil {
		t.Fatal(err)
	}
	m := &reader{claims: []casework.Claim{{Text: "See the saved copy.", Refs: []int{1}}}}
	s := assist.New(store, m, time.Now)
	out, err := s.Ask(t.Context(), assist.Request{Section: "policies", PolicyName: "tenant-policy", Topic: "policy-detail", Question: "What can I verify?"})
	if err != nil || out.Draft != nil || !strings.Contains(m.brief.Document, "current kernel status for this policy is unavailable") || strings.Contains(m.brief.Document, "tenant-policy") || strings.Contains(m.brief.Document, "hidden YAML") {
		t.Fatalf("offline policy help: %v", err)
	}
}

func TestGraphHelpAliasesOverlappingSelectionKeysBeforeRemoteDisclosure(t *testing.T) {
	g, err := decision.NewGraph(decision.Fields{Name: "tenant", Revision: 1, Enter: "true", Start: "tenant-private", Steps: []decision.Step{{Name: "tenant-private", Kind: decision.KindAction, Ask: "Confidential operator label", Propose: decision.ProposeReview}}})
	if err != nil {
		t.Fatal(err)
	}
	m := &reader{claims: []casework.Claim{{Text: "Review the proposed action.", Refs: []int{1}}}}
	s := assist.NewLive(porttest.NewStore(), m, time.Now, assist.Runtime{Graph: func(name string) (decision.Graph, bool) { return g, name == g.Name() }})
	q := assist.Request{Section: "graphs", GraphName: g.Name(), GraphStep: g.Start(), Question: "Explain TENANT-PRIVATE in tenant and tenant-private."}
	out, err := s.Ask(t.Context(), q)
	if err != nil {
		t.Fatal(err)
	}
	wire := strings.ToLower(m.question + " " + m.brief.Document)
	if strings.Contains(wire, "tenant") || strings.Contains(wire, "private") || strings.Contains(wire, "confidential operator label") {
		t.Fatal("a selected graph key or local step label crossed the model boundary")
	}
	if !strings.Contains(m.question, "the selected step") || len(out.Sources) < 2 {
		t.Fatal("selected graph/step context was lost")
	}
}

func TestAssistantAddressesExternalDottedPolicyWithoutDisclosingItsName(t *testing.T) {
	name := strings.Repeat("a", 45) + "." + strings.Repeat("b", 45)
	m := &reader{claims: []casework.Claim{{Text: "Verify the load.", Refs: []int{1}}}}
	s := assist.NewLive(porttest.NewStore(), m, time.Now, assist.Runtime{Policy: func(_ context.Context, got string) (policy.Policy, error) {
		if got != name {
			t.Fatal("wrong external policy")
		}
		return policy.Policy{Name: name}, nil
	}})
	_, err := s.Ask(t.Context(), assist.Request{Section: "policies", PolicyName: name, Question: "Explain " + name, Topic: "policy-detail"})
	if err != nil || strings.Contains(m.question, name) || !strings.Contains(m.question, "the selected policy") {
		t.Fatal("a DNS-subdomain selection must stay locally identifiable and privately aliased")
	}
}
