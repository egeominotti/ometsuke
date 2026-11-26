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
	Section, Question string
	Entry             ledger.EntryID
	DraftPolicy       bool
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
	store  port.UnitOfWork
	reader Reader
	clock  func() time.Time
}

func New(store port.UnitOfWork, reader Reader, clock func() time.Time) *Service {
	return &Service{store: store, reader: reader, clock: clock}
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
	if q.Section != "policies" && strings.ContainsAny(q.Question, "/\\") {
		return out, errs.Invalid("Keep paths and URLs on this host", "Ask about the selected activity without including a path or URL.")
	}
	if (q.DraftPolicy && q.Section != "policies") || (q.Entry != "" && q.Section != "events" && q.Section != "tree") {
		return out, errs.Invalid("Invalid section context", "Select an entry in Events or Process tree, or request a policy draft in Policies.")
	}
	var facts []fact
	err := s.store.Read(ctx, func(r port.Repos) (err error) {
		facts, err = s.facts(ctx, r, &q)
		return err
	})
	if err != nil {
		return out, err
	}
	q.Question, _ = disclosure.Redact(q.Question)
	if len(facts) == 0 {
		return out, errs.Conflict("No recorded evidence for this question", "Record relevant activity and ask again.")
	}
	var doc strings.Builder
	for i, f := range facts {
		fmt.Fprintf(&doc, "[%d] %s\n", i+1, f.public)
		out.Sources = append(out.Sources, Source{N: i + 1, Label: f.label})
	}
	task := "Explain recorded " + q.Section + " activity using only the numbered facts. Cite a source number in every claim."
	if q.DraftPolicy {
		task = "Recommend one of the numbered monitor-only watch candidates. Cite that candidate in the first claim and explain the scope using the facts. Do not invent file paths or write policy text."
	}
	answer, err := s.reader.AnswerBrief(ctx, port.Brief{Proposal: task, Document: doc.String(), Evidence: len(facts)}, q.Question)
	if err != nil {
		return Response{}, err
	}
	out.Model, out.Claims = answer.Model, answer.Claims
	if len(out.Claims) == 0 || slices.ContainsFunc(out.Claims, func(claim casework.Claim) bool {
		return len(claim.Refs) == 0 || slices.ContainsFunc(claim.Refs, func(n int) bool { return n < 1 || n > len(facts) })
	}) {
		return Response{}, errs.Unavailable("The answer did not cite the supplied evidence", "Try again to request a cited answer.")
	}
	if q.DraftPolicy {
		for _, n := range out.Claims[0].Refs {
			if candidate := facts[n-1].draft; candidate != nil {
				if out.Draft != nil && out.Draft != candidate {
					return Response{}, errs.Unavailable("The answer cited multiple watch candidates", "Ask again to request one monitoring suggestion.")
				}
				out.Draft = candidate
			}
		}
		if out.Draft == nil {
			return Response{}, errs.Unavailable("The answer did not cite a watch candidate", "Ask again to request a supported monitoring suggestion.")
		}
	}
	return out, nil
}
