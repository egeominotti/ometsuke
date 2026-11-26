package port

import (
	"context"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type AnswerRow struct {
	Question string
	Claims   []casework.Claim
	At       time.Time
}

type ExplanationRepository interface {
	PutCase(ctx context.Context, id int, state string, e casework.Explanation) error
	Case(ctx context.Context, id int) (string, casework.Explanation, error)
	Writing(ctx context.Context) ([]int, error)
	AddAnswer(ctx context.Context, id int, question string, claims []casework.Claim, at time.Time) error
	Answers(ctx context.Context, id int) ([]AnswerRow, error)
	PutEntry(ctx context.Context, id ledger.EntryID, e casework.Explanation) error
	Entry(ctx context.Context, id ledger.EntryID) (casework.Explanation, error)
}
