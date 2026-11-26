package sqlite

import (
	"context"
	"github.com/egeominotti/ometsuke/internal/app/decide"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/app/spend"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"testing"
	"time"
)

// Exercise the same bounded evaluation publisher as ingest while the WAL
// test's readers and writer contend. The synthetic workload closes at the
// shipped graph's first local path check and needs no provider.
func walEvaluator(t *testing.T, store *Store) (*decide.Service, func()) {
	t.Helper()
	g, err := decision.NewGraph(decision.Fields{Name: "wal", Revision: 1, Enter: porttest.ExprEnter, Start: "path", Steps: []decision.Step{
		{Name: "path", Kind: decision.KindRead, Expr: porttest.ExprWritablePath, Exits: map[decision.Answer]string{decision.No: decision.Close, decision.Yes: "review"}},
		{Name: "review", Kind: decision.KindAction, Propose: decision.ProposeReview},
	}})
	if err != nil {
		t.Fatal(err)
	}
	s, err := decide.New([]decision.Graph{g}, porttest.NewExpressions(), nil, porttest.NewScreener(), spend.NewMeter(store, 0, time.Now), spend.DefaultPrices(), store, time.Now, decide.Options{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { defer close(done); s.Run(ctx) }()
	return s, func() { cancel(); <-done }
}
