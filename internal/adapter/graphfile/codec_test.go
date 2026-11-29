package graphfile_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/graphfile"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
)

func TestCodecFormatRoundTripAndDirWriter(t *testing.T) {
	orig, err := decision.NewGraph(decision.Fields{
		Name:     "roundtrip-test",
		About:    "Checks judged and investigated round-trip formatting.",
		Revision: 3,
		Judge:    decision.JudgePin{Name: "jev", Version: "jev-2026-01"},
		Enter:    `event.kind == "exec"`,
		Settle:   2 * time.Second,
		Start:    "check-bin",
		Steps: []decision.Step{
			{
				Name: "check-bin", Kind: decision.KindRead, Ask: "From /tmp?", Expr: `process.binary.startsWith("/tmp/")`,
				Exits: map[decision.Answer]string{decision.Yes: "judge-intent", decision.No: decision.Close},
				Says:  map[decision.Answer]string{decision.Yes: "ran from tmp"},
			},
			{
				Name: "judge-intent", Kind: decision.KindJudged, Ask: "Malicious?", Proposition: "Malicious binary execution.",
				Evidence:   decision.Evidence{Scope: decision.ScopeProcessTree, Window: time.Minute, MaxEntries: 15},
				Thresholds: decision.Thresholds{No: 0.2, Yes: 0.85},
				Exits:      map[decision.Answer]string{decision.Yes: "investigate", decision.No: decision.Close, decision.Uncertain: "review"},
			},
			{
				Name: "investigate", Kind: decision.KindInvestigated, Ask: "Confirm with AI?", Proposition: "Confirm staging pattern.",
				Evidence: decision.Evidence{Scope: decision.ScopeContainer, Window: 30 * time.Second, MaxEntries: 10},
				Exits:    map[decision.Answer]string{decision.Yes: "isolate", decision.No: decision.Close, decision.Uncertain: "review"},
			},
			{Name: "isolate", Kind: decision.KindAction, Ask: "Isolate", Propose: decision.ProposeIsolate},
			{Name: "review", Kind: decision.KindAction, Ask: "Review", Propose: decision.ProposeReview},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	codec := graphfile.Codec{}
	raw, err := codec.Format(orig)
	if err != nil {
		t.Fatalf("Format: %v", err)
	}
	parsed, err := codec.Parse("roundtrip-test.yaml", []byte(raw))
	if err != nil {
		t.Fatalf("Parse formatted YAML: %v\n%s", err, raw)
	}
	if parsed.Name() != orig.Name() || parsed.Revision() != orig.Revision() || len(parsed.Steps()) != len(orig.Steps()) {
		t.Fatalf("roundtrip mismatch: got %+v vs %+v", parsed, orig)
	}

	dir := t.TempDir()
	w := graphfile.NewDirWriter(dir)
	if err := w.Write(orig.Name(), raw); err != nil {
		t.Fatalf("DirWriter.Write: %v", err)
	}
	st, err := os.Stat(filepath.Join(dir, "roundtrip-test.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("file mode %o, want 0600", st.Mode().Perm())
	}
	if err := w.Write("../escape", raw); err == nil {
		t.Fatal("expected traversal rejection")
	}
}
