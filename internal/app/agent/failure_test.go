package agent_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/agent"
	"github.com/egeominotti/ometsuke/internal/app/ingest"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

var errDisk = errors.New("database or disk is full (13)")

// returned waits for Run's error and puts nil back for the cleanup.
func (r *running) returned(t *testing.T) error {
	t.Helper()
	select {
	case err := <-r.done:
		r.done <- nil
		return err
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return within 5 s")
		return nil
	}
}

func TestAStoreFailureStopsRunWithoutReconnecting(t *testing.T) {
	store := porttest.NewFailingStore(porttest.NewStore())
	store.FailAdds(errDisk)
	d := &porttest.Dialer{Agent: porttest.NewAgent(entries(t, "a")...)}
	r := start(t, d, store, newClock(), agent.Options{Socket: socket, Sleep: newSleeper().Sleep})
	err := r.returned(t)
	if !errors.Is(err, ingest.ErrStore) || !errors.Is(err, errDisk) {
		t.Fatalf("Run = %v, want the store's failure", err)
	}
	if s := r.State().State; s == health.ConnReconnecting || d.Dials() != 1 {
		t.Errorf("state %s after %d dials; a store failure is not a reason to reconnect", s, d.Dials())
	}
}

func TestTheLastFlushFailingComesBackOnCancel(t *testing.T) {
	store := porttest.NewFailingStore(porttest.NewStore())
	d := &porttest.Dialer{Agent: porttest.NewAgent(entries(t, "a")...)}
	r := startFlushing(t, d, store, newClock(), agent.Options{Socket: socket, Sleep: newSleeper().Sleep}, time.Hour)
	eventually(t, "the entry read and held", func() bool { return d.Last() != nil && d.Last().Stream().Received == 1 })
	store.FailAdds(errDisk)
	r.stop()
	if err := r.returned(t); !errors.Is(err, ingest.ErrStore) {
		t.Errorf("Run = %v, want the failure of the last flush", err)
	}
}

func TestAHandoverKeepsTheOldConnectionsStoreFailure(t *testing.T) {
	store := porttest.NewFailingStore(porttest.NewStore())
	first := &porttest.Dialer{Agent: porttest.NewAgent(entries(t, "a")...)}
	d := bySocketGated{socket: first, other: &porttest.Dialer{Agent: porttest.NewAgent()}}
	r := startFlushing(t, d, store, newClock(), agent.Options{Sleep: newSleeper().Sleep}, time.Hour)
	eventually(t, "none", r.in(health.ConnNone))
	if err := r.Connect(context.Background(), socket); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the entry read and held", func() bool { return first.Last() != nil && first.Last().Stream().Received == 1 })
	store.FailAdds(errDisk)
	if err := r.Connect(context.Background(), other); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	if err := r.returned(t); !errors.Is(err, ingest.ErrStore) {
		t.Errorf("Run = %v, want the old connection's store failure", err)
	}
}

func TestAnInvalidErrorStopsRunOnlyFromTheStream(t *testing.T) {
	a := porttest.NewAgent()
	sl := newSleeper()
	sl.hold = 2
	d := &porttest.Dialer{Agent: a}
	// A Runner error that is invalid but not the source's is a broken stream.
	run := func(context.Context, port.Agent) error { return errs.Invalid("Something", "not the stream") }
	sup := agent.New(d, porttest.NewStore(), run, newClock().Now, agent.Options{Socket: socket, Sleep: sl.Sleep}, quiet)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- sup.Run(ctx) }()
	eventually(t, "two pauses", func() bool { return len(sl.pauses()) == 2 })
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Errorf("Run = %v, want it to have reconnected until cancelled", err)
	}
}

func TestTheProblemIsWordsNotRawText(t *testing.T) {
	a := porttest.NewAgent()
	d := &porttest.Dialer{Agent: a}
	sl := newSleeper()
	r := start(t, d, nil, newClock(), agent.Options{Socket: socket, Sleep: sl.Sleep})
	eventually(t, "connected", r.in(health.ConnConnected))
	sl.shut()
	a.BreakWith(errs.Unavailable("Tetragon did not answer", "the event stream broke: Unavailable: error reading from server: EOF"))
	eventually(t, "reconnecting", r.in(health.ConnReconnecting))
	if p := r.State().Problem; p != "the event stream broke" {
		t.Errorf("Problem = %q, want words only", p)
	}
	sl.open()
	eventually(t, "connected again", r.in(health.ConnConnected))
}

func TestADialFailureWithoutWordsSaysOnlyThatTetragonDidNotAnswer(t *testing.T) {
	d := &porttest.Dialer{Agent: porttest.NewAgent()}
	d.Fail(100, errors.New("rpc error: code = Unknown desc = SQLITE_BUSY"))
	sl := newSleeper()
	sl.hold = 1
	r := start(t, d, nil, newClock(), agent.Options{Socket: socket, Sleep: sl.Sleep})
	eventually(t, "one pause", func() bool { return len(sl.pauses()) == 1 })
	if got := r.State(); got.State != health.ConnReconnecting || got.Problem != "Tetragon did not answer" {
		t.Errorf("State = %+v, want reconnecting, in words", got)
	}
}

func TestSinceIsKeptWhileTheStateStays(t *testing.T) {
	d := &porttest.Dialer{Agent: porttest.NewAgent()}
	d.Fail(100, errs.Unavailable("Tetragon did not answer", "no socket"))
	clk := newClock()
	start0 := clk.Now()
	sl := newSleeper()
	sl.hold = 3
	pause := func(ctx context.Context, d time.Duration) error {
		clk.Advance(d) // each pause moves the clock: a new Since would show it
		return sl.Sleep(ctx, d)
	}
	r := start(t, d, nil, clk, agent.Options{Socket: socket, Sleep: pause})
	eventually(t, "three pauses", func() bool { return len(sl.pauses()) == 3 })
	if got := r.State(); got.State != health.ConnReconnecting || !got.Since.Equal(start0) || d.Dials() != 3 {
		t.Errorf("State = %+v after %d dials, want reconnecting since %v, the first failure", got, d.Dials(), start0)
	}
}
