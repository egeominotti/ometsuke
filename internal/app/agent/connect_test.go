package agent_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/agent"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

func TestConnectSavesTheSocket(t *testing.T) {
	store := porttest.NewStore()
	first := &porttest.Dialer{Agent: porttest.NewAgent(entries(t, "a")...)}
	r := start(t, first, store, newClock(), agent.Options{Sleep: newSleeper().Sleep})
	eventually(t, "none", r.in(health.ConnNone))
	if first.Dials() != 0 {
		t.Fatalf("a supervisor without a socket dialled %d times", first.Dials())
	}
	if err := r.Connect(context.Background(), socket); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	eventually(t, "connected", func() bool { return r.in(health.ConnConnected)() && stored(t, store) == 1 })
	r.stop()
	<-r.done
	r.done <- nil

	second := &porttest.Dialer{Agent: porttest.NewAgent()}
	next := start(t, second, store, newClock(), agent.Options{Sleep: newSleeper().Sleep})
	eventually(t, "connected at start to the saved socket", next.in(health.ConnConnected))
	if got := next.State().Socket; got != socket || second.Dials() != 1 {
		t.Errorf("the next start dialled %d times, socket %q; want once, %q", second.Dials(), got, socket)
	}
}

func TestConnectWhileReplayingIsAConflict(t *testing.T) {
	d := &porttest.Dialer{Agent: porttest.NewAgent()}
	sup := agent.New(d, porttest.NewStore(), nil, newClock().Now, agent.Options{Replaying: true}, quiet)
	err := sup.Connect(context.Background(), socket)
	if title, _, _ := errs.Words(err); !errors.Is(err, errs.ErrConflict) || title != "This instance replays a recording." {
		t.Errorf("Connect = %v, want the conflict \"This instance replays a recording.\"", err)
	}
	if d.Dials() != 0 || sup.State().State != health.ConnReplay {
		t.Errorf("dials %d, state %+v; want none and replay", d.Dials(), sup.State())
	}
	if _, err := sup.Agent(); !errors.Is(err, errs.ErrNotConfigured) {
		t.Errorf("Agent while replaying = %v, want errs.ErrNotConfigured", err)
	} else if title, detail, _ := errs.Words(err); title != agent.ReplayingTitle || detail != agent.ReplayingDetail {
		t.Errorf("Agent while replaying says %q, %q", title, detail)
	}
}

func TestConnectOverTheFlagIsAConflict(t *testing.T) {
	d := &porttest.Dialer{Agent: porttest.NewAgent()}
	r := start(t, d, nil, newClock(), agent.Options{Socket: socket, Sleep: newSleeper().Sleep})
	eventually(t, "connected", r.in(health.ConnConnected))
	err := r.Connect(context.Background(), other)
	if title, _, _ := errs.Words(err); !errors.Is(err, errs.ErrConflict) ||
		title != "The socket is set by -tetragon; start Ometsuke without it to connect from here." {
		t.Errorf("Connect = %v, want the -tetragon conflict", err)
	}
	if d.Dials() != 1 {
		t.Errorf("dials = %d, want 1", d.Dials())
	}
}

func TestASocketThatIsNotUnixIsInvalid(t *testing.T) {
	d := &porttest.Dialer{Agent: porttest.NewAgent()}
	r := start(t, d, nil, newClock(), agent.Options{Sleep: newSleeper().Sleep})
	for _, bad := range []string{"", "tcp://127.0.0.1:54321", "unix://relative.sock", "/var/run/tetragon/tetragon.sock"} {
		if err := r.Connect(context.Background(), bad); !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("Connect(%q) = %v, want errs.ErrInvalid", bad, err)
		}
	}
	if d.Dials() != 0 {
		t.Errorf("dials = %d, want 0", d.Dials())
	}
}

func TestPermissionDeniedSaysWhatToDo(t *testing.T) {
	d := &porttest.Dialer{Agent: porttest.NewAgent()}
	denied := errs.Unavailable("Tetragon did not answer",
		"the account running Ometsuke may not open /var/run/tetragon/tetragon.sock: add it to the socket's group, or run Ometsuke as root")
	d.Fail(1, denied)
	store := porttest.NewStore()
	r := start(t, d, store, newClock(), agent.Options{Sleep: newSleeper().Sleep})
	eventually(t, "none", r.in(health.ConnNone))
	if err := r.Connect(context.Background(), socket); err != denied {
		t.Errorf("Connect = %v, want the dialer's error unchanged", err)
	}
	if got := r.State(); got.State != health.ConnNone {
		t.Errorf("State = %+v, want none", got)
	}
	if _, err := getSocket(store); !errors.Is(err, errs.ErrNotFound) {
		t.Errorf("a socket that could not be opened was saved: %v", err)
	}
	if _, err := r.Agent(); !errors.Is(err, errs.ErrNotConfigured) {
		t.Errorf("Agent = %v, want errs.ErrNotConfigured", err)
	} else if title, detail, _ := errs.Words(err); title != agent.NotConnectedTitle || detail != agent.NotConnectedDetail {
		t.Errorf("Agent says %q, %q", title, detail)
	}
}

func TestConnectingTwiceReplacesTheConnection(t *testing.T) {
	release := make(chan struct{})
	slow := &gated{Dialer: &porttest.Dialer{Agent: porttest.NewAgent()}, entered: make(chan struct{}, 1), release: release}
	fast := &porttest.Dialer{Agent: porttest.NewAgent()}
	d := bySocketGated{socket: slow, other: fast}
	r := start(t, d, nil, newClock(), agent.Options{Sleep: newSleeper().Sleep})
	eventually(t, "none", r.in(health.ConnNone))

	var wg sync.WaitGroup
	errc := make(chan error, 2)
	wg.Go(func() { errc <- r.Connect(context.Background(), socket) })
	<-slow.entered
	wg.Go(func() { errc <- r.Connect(context.Background(), other) })
	time.Sleep(20 * time.Millisecond)
	if n := fast.Dials(); n != 0 {
		t.Errorf("the second Connect dialled while the first was dialling (%d)", n)
	}
	close(release)
	wg.Wait()
	close(errc)
	for err := range errc {
		if err != nil {
			t.Errorf("Connect: %v", err)
		}
	}
	eventually(t, "connected to the second socket", func() bool { return r.in(health.ConnConnected)() && r.State().Socket == other })
	if _, err := slow.Last().Info(context.Background()); !errors.Is(err, errs.ErrUnavailable) {
		t.Errorf("the first connection is still open: %v", err)
	}
	if live, err := r.Agent(); err != nil || live != port.Agent(fast.Last()) {
		t.Errorf("Agent = %v, %v; want the second", live, err)
	}
}

// gated is a dialer whose dials wait for release, after saying so.
type gated struct {
	*porttest.Dialer
	entered chan struct{}
	release chan struct{}
}

func (g *gated) Dial(ctx context.Context, addr string) (port.Agent, error) {
	select {
	case g.entered <- struct{}{}:
	default:
	}
	<-g.release
	return g.Dialer.Dial(ctx, addr)
}

type bySocketGated map[string]port.AgentDialer

func (b bySocketGated) Dial(ctx context.Context, addr string) (port.Agent, error) {
	return b[addr].Dial(ctx, addr)
}

func getSocket(store port.UnitOfWork) (string, error) {
	ctx := context.Background()
	var v string
	err := store.Read(ctx, func(r port.Repos) (err error) {
		v, err = r.Settings().Get(ctx, agent.SocketSetting)
		return err
	})
	return v, err
}

func TestConnectFinishingAfterShutdownRecordsNothing(t *testing.T) {
	d := &gated{Dialer: &porttest.Dialer{Agent: porttest.NewAgent()}, entered: make(chan struct{}, 1), release: make(chan struct{})}
	r := start(t, d, nil, newClock(), agent.Options{Operator: "ada"})
	result := make(chan error, 1)
	go func() { result <- r.Connect(context.Background(), socket) }()
	<-d.entered
	r.stop()
	<-r.done
	r.done <- nil
	close(d.release)
	if err := <-result; !errors.Is(err, errs.ErrUnavailable) {
		t.Fatalf("Connect after shutdown = %v, want unavailable", err)
	}
	if socket, err := getSocket(r.store); !errors.Is(err, errs.ErrNotFound) {
		t.Errorf("saved socket after refusal = %q, %v", socket, err)
	}
	if got := records(t, r.store); len(got) != 0 {
		t.Errorf("audit after refusal = %+v", got)
	}
	if _, err := d.Last().Info(context.Background()); !errors.Is(err, errs.ErrUnavailable) {
		t.Errorf("the refused connection is still open: %v", err)
	}
}

func TestConnectingToTheConnectedSocketChangesNothing(t *testing.T) {
	d := &porttest.Dialer{Agent: porttest.NewAgent()}
	r := start(t, d, nil, newClock(), agent.Options{Sleep: newSleeper().Sleep})
	eventually(t, "none", r.in(health.ConnNone))
	if err := r.Connect(context.Background(), socket); err != nil {
		t.Fatal(err)
	}
	eventually(t, "connected", r.in(health.ConnConnected))
	live := d.Last()
	if err := r.Connect(context.Background(), socket); err != nil {
		t.Fatalf("Connect again: %v", err)
	}
	time.Sleep(20 * time.Millisecond)
	if d.Dials() != 1 || r.State().State != health.ConnConnected {
		t.Errorf("dials %d, state %+v; want the connection kept", d.Dials(), r.State())
	}
	if _, err := live.Info(context.Background()); err != nil {
		t.Errorf("the connection was closed: %v", err)
	}
}

func TestConnectTakesOverADialInProgress(t *testing.T) {
	hung := &hanging{entered: make(chan struct{}, 1)}
	fast := &porttest.Dialer{Agent: porttest.NewAgent()}
	r := start(t, bySocketGated{socket: hung, other: fast}, nil, newClock(), agent.Options{Socket: "", Sleep: newSleeper().Sleep})
	// A saved socket that hangs: Run dials it at start.
	if err := r.store.Do(context.Background(), func(rp port.Repos) error {
		return rp.Settings().Put(context.Background(), agent.SocketSetting, socket)
	}); err != nil {
		t.Fatal(err)
	}
	r.stop()
	<-r.done
	r.done <- nil
	next := start(t, bySocketGated{socket: hung, other: fast}, r.store, newClock(), agent.Options{Sleep: newSleeper().Sleep})
	<-hung.entered
	if err := next.Connect(context.Background(), other); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	if got := next.State(); got.Socket != other || got.Problem != "" {
		t.Errorf("right after Connect the state is %+v, want the new socket without a problem", got)
	}
	eventually(t, "connected to the new socket", func() bool { return next.in(health.ConnConnected)() && next.State().Socket == other })
	if !hung.cancelled() {
		t.Error("the dial in progress was not cancelled")
	}
}

// hanging is a dialer whose dial waits for its context, then fails with
// its error.
type hanging struct {
	entered chan struct{}
	mu      sync.Mutex
	gone    bool
}

func (h *hanging) Dial(ctx context.Context, _ string) (port.Agent, error) {
	select {
	case h.entered <- struct{}{}:
	default:
	}
	<-ctx.Done()
	h.mu.Lock()
	h.gone = true
	h.mu.Unlock()
	return nil, errs.Unavailable("Tetragon did not answer", "GetVersion did not answer")
}

func (h *hanging) cancelled() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.gone
}
