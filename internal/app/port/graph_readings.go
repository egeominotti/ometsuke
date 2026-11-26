package port

import (
	"context"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// GraphReadings counts the evaluations of one graph revision and the answers
// to one of its steps. Rejected counts yes answers linked to a rejected case.
type GraphReadings struct{ Reached, No, Uncertain, Yes, Rejected int }

// JudgmentKey identifies a recorded answer within its original graph evaluation.
type JudgmentKey struct {
	Entry    ledger.EntryID
	Graph    string
	Revision int
	Step     string
	Pin      decision.JudgePin
}

type GraphReader interface {
	// RecordedProbability reads only a judged answer matching every part of the key.
	RecordedProbability(context.Context, JudgmentKey) (probability float64, found bool, err error)
	GraphReadings(context.Context, string, int, string, time.Time) (GraphReadings, error)
}
