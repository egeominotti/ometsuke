package port

import (
	"context"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"iter"
	"time"
)

// CaseRoute carries only the stored path and its terminal proposal.
type CaseRoute struct {
	ID      int
	Propose string
	Route   decision.Route
}
type CaseRepository interface {
	// GraphRoutes streams cases for exactly this graph revision, newest opening first.
	GraphRoutes(context.Context, string, int) iter.Seq2[CaseRoute, error]
	Add(context.Context, casework.Case) (int, error)
	Put(context.Context, casework.Case) error
	Get(context.Context, int) (casework.Case, error)
	WaitingCount(context.Context) (int, error)
	// Waiting returns the newest cases first. A zero limit returns all waiting cases.
	Waiting(ctx context.Context, limit int) ([]casework.Case, error)
	Sealed(context.Context, time.Time) ([]casework.Case, error)
	WaitingFor(context.Context, string, string, ledger.ContainerID) (casework.Case, error)
	WithEvidence(context.Context, ledger.EntryID) (casework.Case, error)
	// NewestIDWithProcessEvidence orders citing cases by opening time, then ID.
	NewestIDWithProcessEvidence(context.Context, ledger.ExecID) (int, error)
}

type Evaluation struct {
	Entry    ledger.EntryID
	Graph    string
	Revision int
	At       time.Time
	Outcome  string
	Case     int
	Error    string
}
type JudgmentRow struct {
	Entry       ledger.EntryID
	Graph       string
	Revision    int
	Step        string
	Pin         decision.JudgePin
	Judged      bool
	Probability float64
	Answer      decision.Answer
	At          time.Time
}
type EvaluationRepository interface {
	GraphReader
	Exists(context.Context, ledger.EntryID, string) (bool, error)
	Record(context.Context, Evaluation, []JudgmentRow) error
	Dropped(context.Context, string, int) error
	Counts(context.Context, time.Time) (reached, closed, toPerson, dropped int, err error)
	Answers(context.Context, string, string, time.Time) (no, uncertain, yes int, err error)
}
