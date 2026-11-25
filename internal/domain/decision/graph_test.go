package decision_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// docGraph is the five-step graph of docs/decision-graph.md section 3. The
// exits to the steps that document leaves out for brevity (parent-shell,
// look-closer, propose-kill, to-a-person) go to close here.
func docGraph() decision.Fields {
	return decision.Fields{
		Name:     "exec-in-container",
		About:    "Every program started inside a container enters here.",
		Revision: 7,
		Judge:    decision.JudgePin{Name: "jev", Version: "jev-1.13.0"},
		Enter:    `event.kind == "exec" && process.container != null`,
		Settle:   3 * time.Second,
		Start:    "in-image",
		Steps: []decision.Step{
			{
				Name: "in-image", Kind: decision.KindRead,
				Ask:   "Is the binary part of the container image?",
				Expr:  "container.image.contains(process.binary)",
				Exits: map[decision.Answer]string{decision.Yes: decision.Close, decision.No: "downloaded"},
			},
			{
				Name: "downloaded", Kind: decision.KindJudged,
				Ask:         "Was it downloaded from the network and then executed?",
				Proposition: "The binary that was executed had been fetched from a network address by the same process tree in the previous 60 seconds.",
				Evidence:    decision.Evidence{Scope: decision.ScopeProcessTree, Window: time.Minute, MaxEntries: 40},
				Thresholds:  decision.Thresholds{No: 0.15, Yes: 0.85},
				Says:        map[decision.Answer]string{decision.Yes: "put there and executed"},
				Exits: map[decision.Answer]string{
					decision.Yes: "called-out", decision.No: decision.Close, decision.Uncertain: decision.Close,
				},
			},
			{
				Name: "called-out", Kind: decision.KindRead,
				Ask:   "Did it open a connection to the outside?",
				Expr:  `entries.exists(e, e.kind == "kprobe" && e.function == "tcp_connect")`,
				Exits: map[decision.Answer]string{decision.Yes: "confident", decision.No: decision.Close},
			},
			{
				Name: "confident", Kind: decision.KindCheck,
				Ask:   "Is the route confidence 0.90 or more?",
				Expr:  "route_confidence >= 0.90",
				Exits: map[decision.Answer]string{decision.Yes: "propose-isolate", decision.No: decision.Close},
			},
			{Name: "propose-isolate", Kind: decision.KindAction, Ask: "Propose to isolate the container", Propose: decision.ProposeIsolate},
		},
	}
}

// stepOf returns the step of f named name, to change it in place.
func stepOf(t *testing.T, f *decision.Fields, name string) *decision.Step {
	t.Helper()
	for i := range f.Steps {
		if f.Steps[i].Name == name {
			return &f.Steps[i]
		}
	}
	t.Fatalf("no step %q", name)
	return nil
}

func TestNewGraphBuildsTheDocumentedGraph(t *testing.T) {
	g, err := decision.NewGraph(docGraph())
	if err != nil {
		t.Fatalf("NewGraph: %v", err)
	}
	if g.Name() != "exec-in-container" || g.Revision() != 7 || g.Start() != "in-image" || g.Settle() != 3*time.Second {
		t.Errorf("graph = %s rev %d start %s settle %v", g.Name(), g.Revision(), g.Start(), g.Settle())
	}
	if g.Judge() != (decision.JudgePin{Name: "jev", Version: "jev-1.13.0"}) || g.About() == "" || g.Enter() == "" {
		t.Errorf("judge %+v, about %q, enter %q", g.Judge(), g.About(), g.Enter())
	}
	var names []string
	for _, s := range g.Steps() {
		names = append(names, s.Name)
	}
	if got := strings.Join(names, " "); got != "in-image downloaded called-out confident propose-isolate" {
		t.Errorf("Steps() order = %s", got)
	}
	s, ok := g.Step("downloaded")
	if !ok || s.Kind != decision.KindJudged || s.Thresholds.Yes != 0.85 {
		t.Errorf("Step(downloaded) = %+v, %v", s, ok)
	}
	if _, ok := g.Step("look-closer"); ok {
		t.Error("Step(look-closer) found a step the graph does not have")
	}
}

func TestGraphIsNotChangedThroughWhatItReturns(t *testing.T) {
	f := docGraph()
	g, err := decision.NewGraph(f)
	if err != nil {
		t.Fatal(err)
	}
	stepOf(t, &f, "in-image").Exits[decision.Yes] = "downloaded"
	g.Steps()[0].Exits[decision.Yes] = "downloaded"
	s, _ := g.Step("downloaded")
	s.Says[decision.Yes] = "changed"
	g.Steps()[1].Name = "changed"
	if s, _ := g.Step("in-image"); s.Exits[decision.Yes] != decision.Close {
		t.Errorf("in-image yes = %q, want close", s.Exits[decision.Yes])
	}
	if s, _ := g.Step("downloaded"); s.Says[decision.Yes] != "put there and executed" {
		t.Errorf("downloaded says yes = %q", s.Says[decision.Yes])
	}
}

func TestNewGraphPin(t *testing.T) {
	f := docGraph()
	f.Judge.Version = "jev-1.14.0"
	if _, err := decision.NewGraph(f); err != nil {
		t.Errorf("pin jev-1.14.0: %v", err)
	}
	for _, pin := range []decision.JudgePin{
		{Name: "jev", Version: "jev-latest"},
		{Name: "jev", Version: "jev-1.14.0-preview"},
		{Name: "jev", Version: "latest"},
		{Name: "jev", Version: "jev-LATEST"},
		{Name: "jev", Version: "jev-1.14.0-Preview"},
		{Name: "jev", Version: "jev-latest "},
		{Name: "jev", Version: " jev-1.14.0"},
		{Name: "jev", Version: ""},
		{Name: "", Version: "jev-1.14.0"},
	} {
		f.Judge = pin
		_, err := decision.NewGraph(f)
		if !errors.Is(err, errs.ErrInvalid) || !strings.Contains(err.Error(), "pin an exact version: thresholds are only valid for the version they were tuned on") {
			t.Errorf("pin %+v: %v, want the exact-version refusal", pin, err)
		}
	}
}

func TestNewGraphWithoutJudgedStepsNeedsNoPin(t *testing.T) {
	f := decision.Fields{
		Name: "read-only", Revision: 1, Start: "in-tmp",
		Steps: []decision.Step{
			{Name: "in-tmp", Kind: decision.KindRead, Expr: "true", Exits: map[decision.Answer]string{decision.Yes: "review", decision.No: decision.Close}},
			{Name: "review", Kind: decision.KindAction, Propose: decision.ProposeReview},
		},
	}
	if _, err := decision.NewGraph(f); err != nil {
		t.Errorf("NewGraph without a judged step or a pin: %v", err)
	}
}

func TestNewGraphAcceptsTheEdgesOfEachBound(t *testing.T) {
	for name, change := range map[string]func(*decision.Fields){
		"settle 0":      func(f *decision.Fields) { f.Settle = 0 },
		"settle 60 s":   func(f *decision.Fields) { f.Settle = time.Minute },
		"window 1 s":    func(f *decision.Fields) { f.Steps[1].Evidence.Window = time.Second },
		"window 1 h":    func(f *decision.Fields) { f.Steps[1].Evidence.Window = time.Hour },
		"one entry":     func(f *decision.Fields) { f.Steps[1].Evidence.MaxEntries = 1 },
		"63 characters": func(f *decision.Fields) { f.Name = strings.Repeat("a", 63) },
		"container":     func(f *decision.Fields) { f.Steps[1].Evidence.Scope = decision.ScopeContainer },
		"32 steps":      func(f *decision.Fields) { f.Steps = chain(32) },
	} {
		f := docGraph()
		change(&f)
		if _, err := decision.NewGraph(f); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
