package ingest

import (
	"context"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestSettledContainersStayBounded(t *testing.T) {
	base := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	const limit = 4096
	const total = limit + 200
	entries := make([]ledger.Entry, total)
	for i := range total {
		cid := ledger.ContainerID(fmt.Sprintf("c-%05d", i))
		entries[i] = porttest.MakeEntry(t, porttest.Spec{
			Kind:      ledger.KindExec,
			Exec:      ledger.ExecID(fmt.Sprintf("e-%05d", i)),
			Binary:    "/bin/true",
			Container: cid,
			At:        base.Add(time.Duration(i) * time.Millisecond),
		})
	}
	s := New(porttest.Source(entries...), &porttest.Containers{}, porttest.NewStore(), &porttest.Recorder{}, Config{BatchSize: 500, FlushEvery: time.Hour}, slog.New(slog.DiscardHandler))
	if err := s.Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(s.settled) > limit {
		t.Fatalf("settled cache grew to %d entries, want <= %d", len(s.settled), limit)
	}
}
