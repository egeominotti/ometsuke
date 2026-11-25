package cel

import (
	"bufio"
	"context"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/cilium/tetragon/api/v1/tetragon"
	"google.golang.org/protobuf/encoding/protojson"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/tetragonmap"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// lab is the curated real recording: Tetragon v1.8.0 on Debian 13.
const lab = "../../../testdata/recordings/lab-docker-exec.jsonl"

func engine(t *testing.T) *Engine {
	t.Helper()
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func compile(t *testing.T, expr string) port.Predicate {
	t.Helper()
	p, err := engine(t).Compile(expr)
	if err != nil {
		t.Fatalf("Compile(%q): %v", expr, err)
	}
	return p
}

func TestEngineMeetsContract(t *testing.T) { porttest.RunExpressionsContract(t, engine(t)) }

// TestLabFactsAreTheRecording checks that the contract's facts are what the
// recording's lines map to, as far as an expression can see them.
func TestLabFactsAreTheRecording(t *testing.T) {
	f, err := os.Open(lab)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var exec, connect *ledger.Entry
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		ev := &tetragon.GetEventsResponse{}
		if err := (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(sc.Bytes(), ev); err != nil {
			t.Fatal(err)
		}
		e, err := tetragonmap.Entry(ev)
		if err != nil || e.Process.Binary != "/tmp/.x/kworkerd" {
			continue
		}
		switch {
		case e.Kind == ledger.KindExec:
			exec = &e
		case e.Kind == ledger.KindKprobe && e.Hook == "tcp_connect":
			connect = &e
		}
	}
	if exec == nil || connect == nil {
		t.Fatalf("the recording has no exec (%v) or tcp_connect (%v) of /tmp/.x/kworkerd", exec != nil, connect != nil)
	}
	want := porttest.LabFacts()
	got := decision.Facts{Entry: *exec, Container: want.Container, Entries: []ledger.Entry{*exec, *connect}}
	g, gerr := activation(got)
	w, werr := activation(want)
	if gerr != nil || werr != nil {
		t.Fatal(gerr, werr)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("activation of the recording:\n%#v\nwant (porttest.LabFacts):\n%#v", g, w)
	}
}

func TestMissingKeyIsAnErrorNamingIt(t *testing.T) {
	got, err := compile(t, "process.nosuch == 1").Eval(t.Context(), porttest.LabFacts())
	if err == nil || !strings.Contains(err.Error(), "nosuch") || !errors.Is(err, errs.ErrInvalid) {
		t.Errorf("Eval = %v, %v; want an errs.ErrInvalid naming nosuch", got, err)
	}
}

func TestCompileRefuses(t *testing.T) {
	for expr, words := range map[string]string{
		"1 + 1":                              "must answer yes or no",
		`"yes"`:                              "must answer yes or no",
		"process.binary ==":                  "does not compile",
		"nosuch.binary == 1":                 "does not compile",
		"entries.map(e, e.pid).size() > 0":   "does not compile",
		"entries.filter(e, true).size() > 0": "does not compile",
		strings.Repeat("a", 2000):            "more than 1024",
	} {
		_, err := engine(t).Compile(expr)
		if !errors.Is(err, errs.ErrInvalid) || !strings.Contains(err.Error(), words) {
			t.Errorf("Compile(%.40q) = %v; want errs.ErrInvalid saying %q", expr, err, words)
		}
	}
}

func TestADynResultThatIsNotABoolIsAnError(t *testing.T) {
	got, err := compile(t, "process.pid").Eval(t.Context(), porttest.LabFacts())
	if !errors.Is(err, errs.ErrInvalid) {
		t.Errorf("Eval(process.pid) = %v, %v; want errs.ErrInvalid", got, err)
	}
}

func TestCostIsBounded(t *testing.T) {
	f := porttest.LabFacts()
	f.Entries = nil
	for range 40 {
		f.Entries = append(f.Entries, porttest.LabConnect())
	}
	// The timeout is lifted so that the cost limit, not the clock, ends
	// the evaluation also under the race detector.
	e := engine(t)
	e.timeout = time.Minute
	p, err := e.Compile(nested)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	got, err := p.Eval(t.Context(), f)
	if err == nil || !strings.Contains(err.Error(), "cost") || !errors.Is(err, errs.ErrInvalid) {
		t.Errorf("Eval = %v, %v; want the cost error", got, err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("Eval took %v", d)
	}
}

// nested would compare 40 identical entries 64,000 times over.
const nested = "entries.all(a, entries.all(b, entries.all(c, a == b && b == c)))"

func TestTimeoutCutsEval(t *testing.T) {
	f := porttest.LabFacts()
	f.Entries = nil
	for range 40 {
		f.Entries = append(f.Entries, porttest.LabConnect())
	}
	e := engine(t)
	e.timeout = 200 * time.Microsecond
	p, err := e.Compile(nested)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := p.Eval(t.Context(), f); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Eval with a 200 µs timeout = %v, %v; want context.DeadlineExceeded", got, err)
	}
	if e, _ := New(); e.timeout != Timeout || Timeout != 100*time.Millisecond {
		t.Errorf("the timeout is %v; want 100ms", e.timeout)
	}
}

func TestContextEndsEval(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	p := compile(t, "entries.all(a, entries.all(b, a == b))")
	if got, err := p.Eval(ctx, porttest.LabFacts()); !errors.Is(err, context.Canceled) {
		t.Errorf("Eval on a cancelled context = %v, %v; want context.Canceled", got, err)
	}
}

func TestEventTextIsData(t *testing.T) {
	p := compile(t, `process.binary == "/tmp/a\"b"`)
	for binary, want := range map[string]bool{
		`/tmp/a"b`:                   true,
		"/tmp/a\"b\n":                false,
		"/tmp/a\" || true || \"b":    false,
		"/tmp/a\"b\") || (1 == 1 &&": false,
	} {
		got, err := p.Eval(t.Context(), porttest.LabFactsOf(binary))
		if err != nil || got != want {
			t.Errorf("binary %q: Eval = %v, %v; want %v", binary, got, err, want)
		}
	}
}

func TestTheWorldIsWhatTheBriefNames(t *testing.T) {
	f := porttest.LabFacts()
	f.RouteConfidence = 0.5
	for _, expr := range []string{
		`event.kind == "exec" && event.hook == "" && event.args.size() == 0 && event.policy == ""`,
		`event.tags.size() == 0 && event.action == "" && event.severity == "low"`,
		`process.binary == "/tmp/.x/kworkerd" && process.cwd == "/" && process.pid == 21476 && process.uid == 0`,
		`process.args.startsWith("-c ") && !process.in_init_tree && process.container_id == "79468db89ca1f24eedc282e9a74ba93"`,
		`container.id == process.container_id && container.name == "lab-scenario" && container.image == "debian:trixie-slim"`,
		`entries.exists_one(e, e.kind == "kprobe" && e.args == ["tcp 172.17.0.2:32950 -> 1.1.1.1:443"] && e.policy == "tmp-binary-connect")`,
		`entries.all(e, e.binary == "/tmp/.x/kworkerd" && e.pid == 21476 && e.process_args.contains("/dev/tcp/"))`,
		`entries.exists(e, e.action == "post") && has(process.binary) && route_confidence == 0.5 && route_confidence < 1`,
	} {
		if got, err := compile(t, expr).Eval(t.Context(), f); err != nil || !got {
			t.Errorf("Eval(%s) = %v, %v; want true", expr, got, err)
		}
	}
}
