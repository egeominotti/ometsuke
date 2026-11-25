package graphfile_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/egeominotti/ometsuke/graphs"
	"github.com/egeominotti/ometsuke/internal/adapter/graphfile"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

const shipped = "exec-in-container.yaml"

func shippedBytes(t *testing.T) []byte {
	t.Helper()
	data, err := graphs.FS.ReadFile(shipped)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestTheShippedGraphParses(t *testing.T) {
	g, err := graphfile.Parse(shipped, shippedBytes(t))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, s := range g.Steps() {
		names = append(names, s.Name)
	}
	want := "writable-path dropped called-out confident propose-isolate propose-kill to-a-person"
	if got := strings.Join(names, " "); got != want {
		t.Errorf("steps %q; want %q", got, want)
	}
	if g.Name() != "exec-in-container" || g.Revision() != 1 || g.Start() != "writable-path" {
		t.Errorf("graph %q revision %d start %q", g.Name(), g.Revision(), g.Start())
	}
	if p := g.Judge(); p != (decision.JudgePin{Name: "jev", Version: "jev-1.14.0"}) {
		t.Errorf("pin %+v", p)
	}
	if g.Settle() != 3*time.Second || g.Enter() != porttest.ExprEnter {
		t.Errorf("settle %v enter %q", g.Settle(), g.Enter())
	}
	d, _ := g.Step("dropped")
	if d.Thresholds != (decision.Thresholds{No: 0.15, Yes: 0.85}) ||
		d.Evidence != (decision.Evidence{Scope: decision.ScopeProcessTree, Window: 60 * time.Second, MaxEntries: 40}) {
		t.Errorf("dropped: thresholds %+v evidence %+v", d.Thresholds, d.Evidence)
	}
	if d.Exits[decision.Uncertain] != "to-a-person" || d.Says[decision.Uncertain] != "may have been dropped" {
		t.Errorf("dropped: exits %v says %v", d.Exits, d.Says)
	}
	if a, _ := g.Step("propose-kill"); a.Kind != decision.KindAction || a.Propose != decision.ProposeKill || len(a.Exits) != 0 {
		t.Errorf("propose-kill: %+v", a)
	}
}

// TestTheFakeKnowsTheShippedExpressions keeps porttest's copies of the
// shipped expressions equal to the file, their source.
func TestTheFakeKnowsTheShippedExpressions(t *testing.T) {
	g, err := graphfile.Parse(shipped, shippedBytes(t))
	if err != nil {
		t.Fatal(err)
	}
	for step, want := range map[string]string{
		"writable-path": porttest.ExprWritablePath,
		"called-out":    porttest.ExprCalledOut,
		"confident":     porttest.ExprConfident,
	} {
		if s, _ := g.Step(step); s.Expr != want {
			t.Errorf("step %s: expr %q; porttest has %q", step, s.Expr, want)
		}
	}
}

func TestParseRefuses(t *testing.T) {
	for file, words := range map[string][]string{
		"unknown-key.yaml":     {"unknown-key.yaml", `step "confident"`, "rule"},
		"unknown-top-key.yaml": {"unknown-top-key.yaml", "needs_seal"},
		"no-kind.yaml":         {"no-kind.yaml", `step "confident"`, "kind"},
	} {
		data, err := os.ReadFile(filepath.Join("testdata", file))
		if err != nil {
			t.Fatal(err)
		}
		_, err = graphfile.Parse(file, data)
		if !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("%s: %v; want errs.ErrInvalid", file, err)
			continue
		}
		for _, w := range words {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("%s: %q does not name %q", file, err, w)
			}
		}
	}
	for what, data := range map[string]string{
		"steps a list": "graph: x\nrevision: 1\nstart: a\nsteps: [a]\n",
		"not yaml":     "graph: [\n",
		"too large":    "about: " + strings.Repeat("x", 300_000) + "\n",
	} {
		if _, err := graphfile.Parse("x.yaml", []byte(data)); !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("%s: %v; want errs.ErrInvalid", what, err)
		}
	}
}

// dir writes files into a new directory and returns it.
func dir(t *testing.T, files map[string]string) string {
	t.Helper()
	d := t.TempDir()
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(d, name), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return d
}

func TestLoadTheBuiltInGraphs(t *testing.T) {
	gs, err := graphfile.Load(graphs.FS, "", porttest.NewExpressions())
	if err != nil || len(gs) != 1 || gs[0].Name() != "exec-in-container" {
		t.Fatalf("Load = %d graphs, %v; want exec-in-container", len(gs), err)
	}
}

func TestADirectoryGraphReplacesTheBuiltIn(t *testing.T) {
	second := strings.Replace(string(shippedBytes(t)), "revision: 1", "revision: 2", 1)
	d := dir(t, map[string]string{shipped: second, "notes.txt": "not a graph"})
	gs, err := graphfile.Load(graphs.FS, d, porttest.NewExpressions())
	if err != nil {
		t.Fatal(err)
	}
	if len(gs) != 1 || gs[0].Revision() != 2 {
		t.Errorf("Load = %d graphs, the first at revision %d; want one at revision 2", len(gs), gs[0].Revision())
	}
}

func TestLoadRefuses(t *testing.T) {
	data := string(shippedBytes(t))
	unknown := strings.Replace(data, porttest.ExprConfident, "route_confidence >= 0.95", 1)
	other := strings.Replace(data, "revision: 1", "revision: 3", 1)
	for what, tc := range map[string]struct {
		dir   string
		words []string
	}{
		"two files, one graph": {
			dir(t, map[string]string{"a.yaml": data, "b.yaml": other}),
			[]string{"a.yaml", "b.yaml", "exec-in-container"},
		},
		"an expression that does not compile": {
			dir(t, map[string]string{"mine.yaml": unknown}),
			[]string{"mine.yaml", `step "confident"`},
		},
		"an enter that does not compile": {
			dir(t, map[string]string{"mine.yaml": strings.Replace(data, porttest.ExprEnter, "true", 1)}),
			[]string{"mine.yaml", "enter"},
		},
		"a file that does not parse": {
			dir(t, map[string]string{"bad.yaml": "graph: [\n"}),
			[]string{"bad.yaml"},
		},
		"a directory that does not exist": {
			filepath.Join(t.TempDir(), "nosuch"),
			[]string{"nosuch"},
		},
	} {
		_, err := graphfile.Load(graphs.FS, tc.dir, porttest.NewExpressions())
		if err == nil {
			t.Errorf("%s: Load succeeded", what)
			continue
		}
		for _, w := range tc.words {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("%s: %q does not name %q", what, err, w)
			}
		}
	}
}

func TestTwoBuiltInFilesOfOneGraphAreRefused(t *testing.T) {
	data := shippedBytes(t)
	fsys := fstest.MapFS{"a.yaml": {Data: data}, "b.yaml": {Data: data}}
	if _, err := graphfile.Load(fsys, "", porttest.NewExpressions()); err == nil ||
		!strings.Contains(err.Error(), "a.yaml") || !strings.Contains(err.Error(), "b.yaml") {
		t.Errorf("Load = %v; want an error naming a.yaml and b.yaml", err)
	}
}
