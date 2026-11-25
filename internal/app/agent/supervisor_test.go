package agent_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/agent"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

func TestConnectsAtStartAndIngests(t *testing.T) {
	d := &porttest.Dialer{Agent: porttest.NewAgent(entries(t, "a", "b", "c")...)}
	clk := newClock()
	r := start(t, d, nil, clk, agent.Options{Socket: socket, Filter: "true", Sleep: newSleeper().Sleep})
	eventually(t, "three entries stored", func() bool { return stored(t, r.store) == 3 })
	got := r.State()
	want := health.Connection{State: health.ConnConnected, Socket: socket, Since: clk.Now(), Filter: "true"}
	if got != want {
		t.Errorf("State = %+v, want %+v", got, want)
	}
	if live, err := r.Agent(); err != nil || live != port.Agent(d.Last()) {
		t.Errorf("Agent = %v, %v; want the connected agent", live, err)
	}
}

func TestABrokenStreamReconnects(t *testing.T) {
	es := entries(t, "a", "b", "c")
	a := porttest.NewAgent(es...)
	d := &porttest.Dialer{Agent: a}
	sl := newSleeper()
	r := start(t, d, nil, newClock(), agent.Options{Socket: socket, Sleep: sl.Sleep})
	eventually(t, "connected with three entries", func() bool { return r.in(health.ConnConnected)() && stored(t, r.store) == 3 })

	sl.shut()
	a.Break()
	eventually(t, "reconnecting", r.in(health.ConnReconnecting))
	if p := r.State().Problem; !strings.Contains(p, "the event stream broke") {
		t.Errorf("Problem = %q, want why the stream ended", p)
	}
	if _, err := r.Agent(); !errors.Is(err, errs.ErrUnavailable) {
		t.Errorf("Agent while reconnecting = %v, want errs.ErrUnavailable", err)
	}
	sl.open()
	eventually(t, "dialled again and connected", func() bool { return d.Dials() == 2 && r.in(health.ConnConnected)() })

	more := entries(t, "a", "b", "c", "d")
	eventually(t, "the second connection's stream is open", func() bool {
		a.Send(more[3], es[0])
		return stored(t, r.store) == 4
	})
	time.Sleep(20 * time.Millisecond)
	if n := stored(t, r.store); n != 4 {
		t.Errorf("stored %d entries, want 4: each once", n)
	}
}

func TestDialFailuresBackOff(t *testing.T) {
	d := &porttest.Dialer{Agent: porttest.NewAgent()}
	refused := errs.Unavailable("Tetragon did not answer", "nothing is listening at /var/run/tetragon/tetragon.sock")
	d.Fail(100, refused)
	sl := newSleeper()
	sl.hold = 12
	r := start(t, d, nil, newClock(), agent.Options{Socket: socket, Sleep: sl.Sleep})
	eventually(t, "twelve pauses", func() bool { return len(sl.pauses()) == 12 })
	got := sl.pauses()
	s := time.Second
	if want := []time.Duration{s, 2 * s, 4 * s, 8 * s, 16 * s}; !slices.Equal(got[:5], want) {
		t.Errorf("the first five pauses = %v, want %v", got[:5], want)
	}
	if got[11] != 30*s {
		t.Errorf("the twelfth pause = %v, want 30s", got[11])
	}
	state := r.State()
	if state.State != health.ConnReconnecting || state.Socket != socket || state.Problem != "nothing is listening at /var/run/tetragon/tetragon.sock" {
		t.Errorf("State = %+v, want reconnecting with the dial's detail", state)
	}
}

func TestTheBackoffStartsAgainAfterAMinuteConnected(t *testing.T) {
	s := time.Second
	for _, tc := range []struct {
		name      string
		connected time.Duration
		want      []time.Duration
	}{
		{"after a minute", 61 * s, []time.Duration{s, 2 * s, 4 * s, s, 2 * s}},
		{"before a minute", 59 * s, []time.Duration{s, 2 * s, 4 * s, 8 * s, 16 * s, 30 * s}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := porttest.NewAgent()
			d := &porttest.Dialer{Agent: a}
			down := errs.Unavailable("Tetragon did not answer", "no socket")
			d.Fail(3, down)
			sl := newSleeper()
			clk := newClock()
			r := start(t, d, nil, clk, agent.Options{Socket: socket, Sleep: sl.Sleep})
			eventually(t, "connected after three failures", r.in(health.ConnConnected))
			clk.Advance(tc.connected)
			d.Fail(2, down)
			a.Break()
			eventually(t, "connected again", func() bool { return d.Dials() == 4+3 && r.in(health.ConnConnected)() })
			if got := sl.pauses(); !slices.Equal(got, tc.want) {
				t.Errorf("pauses = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestOnConnectRunsBeforeTheStream(t *testing.T) {
	d := &porttest.Dialer{Agent: porttest.NewAgent(entries(t, "a")...)}
	var mu sync.Mutex
	var calls []uint64 // what the agent had yielded at each call
	onConnect := func(_ context.Context, got port.Agent) {
		mu.Lock()
		defer mu.Unlock()
		calls = append(calls, got.Stream().Received)
	}
	r := start(t, d, nil, newClock(), agent.Options{Socket: socket, OnConnect: onConnect, Sleep: newSleeper().Sleep})
	eventually(t, "connected", func() bool { return stored(t, r.store) == 1 })
	d.Agent.Break()
	eventually(t, "a second stream", func() bool {
		return d.Dials() == 2 && d.Last().Stream().Received == 1 && len(r.streams) == 1 && r.in(health.ConnConnected)()
	})
	mu.Lock()
	defer mu.Unlock()
	if !slices.Equal(calls, []uint64{0, 0}) {
		t.Errorf("OnConnect saw %v yielded events, want one call per connection before its stream: [0 0]", calls)
	}
}

func TestRunEndsWithTheContext(t *testing.T) {
	d := &porttest.Dialer{Agent: porttest.NewAgent(entries(t, "a")...)}
	r := start(t, d, nil, newClock(), agent.Options{Socket: socket, Sleep: newSleeper().Sleep})
	eventually(t, "connected", func() bool { return stored(t, r.store) == 1 })
	r.stop()
	select {
	case err := <-r.done:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Run = %v, want context.Canceled", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return")
	}
	r.done <- nil // for the cleanup
	select {
	case <-r.streams:
	default:
		t.Error("Run returned before the stream it ran had ended")
	}
	if _, err := d.Last().Info(context.Background()); !errors.Is(err, errs.ErrUnavailable) {
		t.Errorf("Info after Run = %v, want the connection closed", err)
	}
}

func TestAStreamTetragonRefusesStopsRun(t *testing.T) {
	a := porttest.NewAgent()
	refused := errs.Invalid("Tetragon refused the event stream", "error compiling CEL expression")
	a.RefuseStreams(refused)
	r := start(t, &porttest.Dialer{Agent: a}, nil, newClock(), agent.Options{Socket: socket, Filter: "nope", Sleep: newSleeper().Sleep})
	select {
	case err := <-r.done:
		if !errors.Is(err, errs.ErrInvalid) || !strings.Contains(err.Error(), "error compiling CEL expression") {
			t.Errorf("Run = %v, want the refusal", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run went on after Tetragon refused the stream")
	}
	r.done <- nil
}

func TestAStreamThatEndsReconnects(t *testing.T) {
	d := &porttest.Dialer{Agent: porttest.NewAgent(entries(t, "a")...).EndAfterEntries()}
	sl := newSleeper()
	sl.hold = 3
	r := start(t, d, nil, newClock(), agent.Options{Socket: socket, Sleep: sl.Sleep})
	eventually(t, "three pauses", func() bool { return len(sl.pauses()) == 3 })
	if d.Dials() != 3 || stored(t, r.store) != 1 {
		t.Errorf("dials %d, stored %d; want 3 and 1", d.Dials(), stored(t, r.store))
	}
	if got := r.State(); got.State != health.ConnReconnecting || got.Problem != "the event stream ended" {
		t.Errorf("State = %+v, want reconnecting because the stream ended", got)
	}
}
