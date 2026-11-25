package ingest_test

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/ingest"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
)

func TestAFailedLookupIsWarnedOnceAMinute(t *testing.T) {
	r := newRig(1) // one lookup of c2 per flush, as it never settles
	r.dir.Err = errBoom
	var logs bytes.Buffer
	s := ingest.New(porttest.Source(fourIn(t, "c2")...), r.dir, r.uow, r.rec, r.conf, slog.New(slog.NewTextHandler(&logs, nil)))
	at := base
	ingest.SetClock(s, func() time.Time { at = at.Add(20 * time.Second); return at })
	if err := s.Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if r.dir.Lookups != 4 {
		t.Fatalf("Lookups = %d, want 4", r.dir.Lookups)
	}
	// Failures at 20, 40, 60 and 80 s: warned at 20 and 80 s.
	if n := strings.Count(logs.String(), "container lookup failed"); n != 2 {
		t.Fatalf("%d warnings for 4 failures over a minute, want 2:\n%s", n, logs.String())
	}
	if !strings.Contains(logs.String(), "suppressed=2") {
		t.Errorf("the second warning does not count the two it held back:\n%s", logs.String())
	}
}
