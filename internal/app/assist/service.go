// Package assist answers an operator's question from numbered, section-specific
// facts. The model receives counts, predefined descriptions and the screened question.
package assist

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/disclosure"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type Request struct {
	Section, Topic, Question              string
	CaseID, PolicyName, SignalID, AlertID string
	GraphName, GraphStep                  string
	UsageFrom, UsageTo                    string
	Entry                                 ledger.EntryID
	DraftPolicy                           bool
}
type Source struct {
	N     int
	Label string
}
type Draft struct{ Activity, Name, Path string }
type Response struct {
	Model   string
	Sources []Source
	Claims  []casework.Claim
	Draft   *Draft
}

// Reader uses the currently configured model and the shared spending meter.
type Reader interface {
	AnswerBrief(context.Context, port.Brief, string) (casework.Explanation, error)
}

type Service struct {
	store   port.UnitOfWork
	reader  Reader
	clock   func() time.Time
	runtime Runtime
}

func New(store port.UnitOfWork, reader Reader, clock func() time.Time) *Service {
	return NewLive(store, reader, clock, Runtime{})
}

func NewLive(store port.UnitOfWork, reader Reader, clock func() time.Time, runtime Runtime) *Service {
	return &Service{store: store, reader: reader, clock: clock, runtime: runtime}
}

// A fact has separate representations for the operator and provider. Paths
// from local observations are kept only in the label and candidate.
type fact struct {
	public, label string
	draft         *Draft
}

func (s *Service) Ask(ctx context.Context, q Request) (Response, error) {
	var out Response
	q.Question = strings.TrimSpace(q.Question)
	if q.Question == "" || utf8.RuneCountInString(q.Question) > 500 || strings.ContainsFunc(q.Question, unicode.IsControl) {
		return out, errs.Invalid("Invalid question", "Write a question of 1 to 500 characters on one line.")
	}
	if (q.Section != "policies" || q.SignalID != "") && strings.ContainsAny(q.Question, "/\\") {
		return out, errs.Invalid("Keep paths and URLs on this host", "Ask about the selected activity without including a path or URL.")
	}
	if err := q.checkContext(); err != nil {
		return out, err
	}
	// A hostname alias such as localhost could otherwise split a Message-ID.
	q.Question, _ = disclosure.RedactAlertMessageIDs(q.Question)
	q.aliasSelection()
	var facts []fact
	err := s.store.Read(ctx, func(r port.Repos) (err error) {
		facts, err = s.facts(ctx, r, &q)
		return err
	})
	if err != nil {
		return out, err
	}
	if !q.DraftPolicy {
		if len(facts) == 0 && observedSections[q.Section] && q.PolicyName == "" {
			facts = append(facts, reading("No recorded evidence is available for this section's sample."))
		}
		local, err := s.runtimeFacts(ctx, &q)
		if err != nil {
			return out, err
		}
		facts = append(facts, local...)
		facts = append(facts, reading("Console guide — %s", sectionGuide[q.Section]))
		if q.Topic != "" {
			facts = append(facts, reading("Console guide — %s", topicGuides[q.Topic].text))
		}
	}
	q.Question, _ = disclosure.Redact(q.Question)
	var doc strings.Builder
	for i, f := range facts {
		fmt.Fprintf(&doc, "[%d] %s\n", i+1, f.public)
		out.Sources = append(out.Sources, Source{N: i + 1, Label: f.label})
	}
	task := "Help the operator use the " + q.Section + " section using only the numbered sources. Distinguish console guidance from local observations. Cite a source number in every claim."
	if q.DraftPolicy {
		task = "Recommend one of the numbered monitor-only watch candidates. Cite that candidate in the first claim and explain the scope using the facts. Do not invent file paths or write policy text."
	}
	operation := "section-question"
	if q.DraftPolicy {
		operation = "watch-draft"
	}
	validate := func(claims []casework.Claim) error { _, err := answerDraft(facts, claims, q.DraftPolicy); return err }
	answer, err := s.reader.AnswerBrief(ctx, port.Brief{Operation: operation, ValidateAnswer: validate, Proposal: task, Document: doc.String(), Evidence: len(facts)}, q.Question)
	if err != nil {
		return Response{}, err
	}
	out.Model, out.Claims = answer.Model, answer.Claims
	out.Draft, err = answerDraft(facts, answer.Claims, q.DraftPolicy)
	if err != nil {
		return Response{}, err
	}
	return out, nil
}

func answerDraft(facts []fact, claims []casework.Claim, draft bool) (*Draft, error) {
	var candidateDraft *Draft
	if len(claims) == 0 || slices.ContainsFunc(claims, func(claim casework.Claim) bool {
		return len(claim.Refs) == 0 || slices.ContainsFunc(claim.Refs, func(n int) bool { return n < 1 || n > len(facts) })
	}) {
		return nil, errs.Unavailable("The answer did not cite the supplied evidence", "Try again to request a cited answer.")
	}
	if draft {
		for _, n := range claims[0].Refs {
			if candidate := facts[n-1].draft; candidate != nil {
				if candidateDraft != nil && candidateDraft != candidate {
					return nil, errs.Unavailable("The answer cited multiple watch candidates", "Ask again to request one monitoring suggestion.")
				}
				candidateDraft = candidate
			}
		}
		if candidateDraft == nil {
			return nil, errs.Unavailable("The answer did not cite a watch candidate", "Ask again to request a supported monitoring suggestion.")
		}
	}
	return candidateDraft, nil
}
