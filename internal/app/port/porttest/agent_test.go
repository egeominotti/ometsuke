package porttest_test

import (
	"errors"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

const socket = "unix:///var/run/tetragon/tetragon.sock"

func agentEntries(t *testing.T, execs ...ledger.ExecID) []ledger.Entry {
	t.Helper()
	at := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	var es []ledger.Entry
	for i, exec := range execs {
		es = append(es, porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: exec, At: at.Add(time.Duration(i) * time.Second)}))
	}
	return es
}

func TestAgentFakeMeetsContract(t *testing.T) {
	es := agentEntries(t, "a", "b", "c")
	porttest.RunAgentContract(t, func(t *testing.T) port.Agent {
		a := porttest.NewAgent(es...).EndAfterEntries()
		t.Cleanup(func() { _ = a.Close() })
		return a
	}, es)
	porttest.RunAgentBreakContract(t, func(t *testing.T) (port.Agent, func()) {
		a := porttest.NewAgent(es...)
		t.Cleanup(func() { _ = a.Close() })
		return a, a.Break
	})
}

// next reads one item from a stream the test consumes in the background.
func next(t *testing.T, items <-chan item) item {
	t.Helper()
	select {
	case it := <-items:
		return it
	case <-time.After(5 * time.Second):
		t.Fatal("the stream yielded nothing within 5 s")
		return item{}
	}
}

type item struct {
	e   ledger.Entry
	err error
}

// consume reads every stream item of a into the returned channel.
func consume(t *testing.T, a port.Agent) <-chan item {
	items := make(chan item, 16)
	go func() {
		defer close(items)
		for e, err := range a.Events(t.Context()) {
			items <- item{e, err}
		}
	}()
	return items
}

func TestAgentFakeSendsToOpenStreamsInOrder(t *testing.T) {
	es := agentEntries(t, "a", "b", "c")
	a := porttest.NewAgent(es[0])
	items := consume(t, a)
	if it := next(t, items); it.e.ID != es[0].ID {
		t.Fatalf("first = %v, want the agent's entry", it)
	}
	a.Send(es[1], es[2])
	a.Break()
	for _, want := range es[1:] {
		if it := next(t, items); it.err != nil || it.e.ID != want.ID {
			t.Fatalf("got %v, want %s", it, want.ID)
		}
	}
	if it := next(t, items); !errors.Is(it.err, errs.ErrUnavailable) {
		t.Fatalf("after the sent entries got %v, want the break", it)
	}
	if got := a.Stream().Received; got != 3 {
		t.Errorf("Received = %d, want 3", got)
	}
}

func TestAgentFakeAnswersTheInfoItIsGiven(t *testing.T) {
	a := porttest.NewAgent()
	want := health.AgentInfo{Version: "v9", Running: false, Detail: "stopped", Probes: []health.Probe{{Name: "lsm"}}}
	a.SetInfo(want, nil)
	got, err := a.Info(t.Context())
	if err != nil || got.Version != "v9" || got.Detail != "stopped" || len(got.Probes) != 1 {
		t.Fatalf("Info = %+v, %v, want %+v", got, err, want)
	}
	boom := errs.Unavailable("Tetragon did not answer", "GetInfo failed")
	a.SetInfo(health.AgentInfo{}, boom)
	if _, err := a.Info(t.Context()); !errors.Is(err, boom) {
		t.Fatalf("Info = %v, want %v", err, boom)
	}
}

func TestAgentFakeStreamCanBeSet(t *testing.T) {
	a := porttest.NewAgent()
	a.SetStream(health.Stream{RateLimited: 7, Skipped: 3, Refused: 2})
	if got := a.Stream(); got.RateLimited != 7 || got.Skipped != 3 || got.Refused != 2 {
		t.Fatalf("Stream = %+v", got)
	}
}

func TestDialerFailsTheNextDialsItIsTold(t *testing.T) {
	agent := porttest.NewAgent(agentEntries(t, "a", "b")...)
	d := &porttest.Dialer{Agent: agent}
	boom := errs.Unavailable("Tetragon did not answer", "no socket")
	d.Fail(2, boom)
	for i := range 2 {
		if _, err := d.Dial(t.Context(), socket); !errors.Is(err, boom) {
			t.Fatalf("dial %d = %v, want %v", i+1, err, boom)
		}
	}
	a, err := d.Dial(t.Context(), socket)
	if err != nil || a != port.Agent(d.Last()) {
		t.Fatalf("third dial = %v, %v, want a connection to the agent", a, err)
	}
	if got := d.Dials(); got != 3 {
		t.Errorf("Dials = %d, want 3", got)
	}
}

func TestDialerRefusesAnAddressThatIsNotASocket(t *testing.T) {
	d := &porttest.Dialer{Agent: porttest.NewAgent()}
	for _, addr := range []string{"tcp://127.0.0.1:1", "unix://relative"} {
		if _, err := d.Dial(t.Context(), addr); !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("Dial(%q) = %v, want ErrInvalid", addr, err)
		}
	}
}

func TestEachDialOpensItsOwnConnection(t *testing.T) {
	es := agentEntries(t, "a", "b")
	d := &porttest.Dialer{Agent: porttest.NewAgent(es...)}
	old, err := d.Dial(t.Context(), socket)
	if err != nil {
		t.Fatal(err)
	}
	oldItems := consume(t, old)
	next(t, oldItems)
	fresh, err := d.Dial(t.Context(), socket)
	if err != nil {
		t.Fatal(err)
	}
	_ = old.Close()
	it := next(t, oldItems)
	for it.err == nil {
		it = next(t, oldItems)
	}
	if !errors.Is(it.err, errs.ErrUnavailable) {
		t.Fatalf("the closed connection's stream ended with %v, want ErrUnavailable", it.err)
	}
	if got := fresh.Stream(); got != (health.Stream{}) {
		t.Errorf("a new connection's Stream = %+v, want zero", got)
	}
	items := consume(t, fresh)
	for _, want := range es {
		if it := next(t, items); it.err != nil || it.e.ID != want.ID {
			t.Fatalf("the new connection yielded %v, want %s: closing the old one must not close it", it, want.ID)
		}
	}
	if _, err := fresh.Info(t.Context()); err != nil {
		t.Errorf("Info on the new connection: %v", err)
	}
}

func TestBreakWithEndsEveryStreamWithTheError(t *testing.T) {
	es := agentEntries(t, "a")
	a := porttest.NewAgent(es...)
	items := consume(t, a)
	next(t, items)
	boom := errors.New("boom")
	a.BreakWith(boom)
	if it := next(t, items); !errors.Is(it.err, boom) {
		t.Fatalf("got %v, want %v", it, boom)
	}
}

func TestRefuseStreamsRefusesBeforeAnyEntry(t *testing.T) {
	a := porttest.NewAgent(agentEntries(t, "a")...)
	refused := errs.ErrInvalid
	a.RefuseStreams(refused)
	var got []error
	for e, err := range a.Events(t.Context()) {
		if err == nil {
			t.Fatalf("a refused stream yielded %s", e.ID)
		}
		got = append(got, err)
	}
	if len(got) != 1 || !errors.Is(got[0], refused) {
		t.Fatalf("Events yielded %v, want one %v", got, refused)
	}
	a.RefuseStreams(nil)
	if it := next(t, consume(t, a)); it.err != nil {
		t.Fatalf("after RefuseStreams(nil) got %v, want an entry", it)
	}
}
