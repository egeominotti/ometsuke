package audit_test

import (
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
)

func TestVerifyChainValidAndTamperDetection(t *testing.T) {
	t0 := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	r1 := audit.ByOmetsuke(t0, audit.ActConnect, "unix:///var/run/tetragon/tetragon.sock", "", "connected")
	r1.ID = 1
	r1.PrevHash = audit.GenesisHash
	r1.RowHash = audit.ComputeHash(r1.PrevHash, r1)

	r2 := audit.ByOmetsuke(t0.Add(time.Second), audit.ActPolicyLoad, "ometsuke-reverse-shell", "", "loaded")
	r2.ID = 2
	r2.PrevHash = r1.RowHash
	r2.RowHash = audit.ComputeHash(r2.PrevHash, r2)

	rep := audit.VerifyChain([]audit.Record{r1, r2})
	if !rep.Valid || rep.ChainedRows != 2 || rep.HeadHash != r2.RowHash {
		t.Fatalf("expected valid chain, got %+v", rep)
	}

	// Field tampering on row 2 must be detected.
	tampered := r2
	tampered.Reason = "modified silently"
	repBad := audit.VerifyChain([]audit.Record{r1, tampered})
	if repBad.Valid || repBad.FirstBrokenID != 2 {
		t.Fatalf("expected tamper detection on row 2, got %+v", repBad)
	}

	// Row deletion in the middle breaks prev_hash continuity.
	repGap := audit.VerifyChain([]audit.Record{r2})
	if repGap.Valid || repGap.FirstBrokenID != 2 {
		t.Fatalf("expected missing predecessor detection on row 2, got %+v", repGap)
	}

	// Legacy pre-migration rows followed by chained rows remain valid.
	legacy := audit.ByOmetsuke(t0.Add(-time.Minute), audit.ActConnect, "legacy", "", "old")
	legacy.ID = 0
	repLeg := audit.VerifyChain([]audit.Record{legacy, r1, r2})
	if !repLeg.Valid || repLeg.LegacyRows != 1 || repLeg.ChainedRows != 2 {
		t.Fatalf("expected valid legacy+chained report, got %+v", repLeg)
	}

	// Streaming verifier produces identical results with O(1) memory.
	v := audit.NewChainVerifier()
	for _, r := range []audit.Record{legacy, r1, r2} {
		if !v.Feed(r) {
			t.Fatalf("streaming verifier unexpectedly rejected row %d", r.ID)
		}
	}
	if got := v.Report(); got != repLeg {
		t.Fatalf("streaming report %+v != batch report %+v", got, repLeg)
	}
}

func BenchmarkChainVerifierStreaming1000(b *testing.B) {
	t0 := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	rows := make([]audit.Record, 1000)
	prev := audit.GenesisHash
	for i := range rows {
		r := audit.ByOmetsuke(t0.Add(time.Duration(i)*time.Second), audit.ActPolicyLoad, "ometsuke-ai-agent-credential-read", "monitor", "bench")
		r.ID = int64(i + 1)
		r.PrevHash = prev
		r.RowHash = audit.ComputeHash(prev, r)
		prev = r.RowHash
		rows[i] = r
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		v := audit.NewChainVerifier()
		for _, r := range rows {
			if !v.Feed(r) {
				b.Fatal("unexpected invalid chain")
			}
		}
		_ = v.Report()
	}
}
