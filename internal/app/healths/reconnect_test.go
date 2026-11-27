package healths_test

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/healths"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/app/view"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

type lossRead func(context.Context) (health.Loss, error)

func (read lossRead) Loss(ctx context.Context) (health.Loss, error) { return read(ctx) }

func TestLateSampleCannotChargeLossesToTheNextConnection(t *testing.T) {
	r := newRig(t, rigOptions{})
	sampling, resume := make(chan struct{}), make(chan struct{})
	reads := 0
	meter := lossRead(func(ctx context.Context) (health.Loss, error) {
		reads++
		if reads == 2 {
			close(sampling)
			<-resume
		}
		return r.meter.Loss(ctx)
	})
	s := healths.New(r.agents, r.store, view.New(r.store), healths.Options{Clock: r.clock.Now, Meter: meter})
	s.Sample(t.Context())
	r.fake.SetStream(health.Stream{Refused: 7})
	done := make(chan struct{})
	go func() { s.Sample(t.Context()); close(done) }()
	<-sampling
	since := r.clock.add(time.Minute)
	next := porttest.NewAgent()
	r.agents.set(health.Connection{State: health.ConnConnected, Socket: socket, Since: since}, next)
	r.clock.add(time.Second)
	close(resume)
	<-done
	next.SetStream(health.Stream{Refused: 2})
	s.Sample(t.Context())
	got := s.Status(t.Context()).Lost
	if got == nil || got.Text != "2" {
		t.Fatalf("losses attributed to the new connection = %+v, want 2", got)
	}
	if es := r.losses(t); len(es) != 2 || es[0].Lost != 7 || !es[0].At.Before(since) {
		t.Fatalf("the old connection's seven losses were not kept at their observation time: %+v", es)
	}
}

type slowInfo struct {
	port.Agent
	started chan struct{}
	resume  chan struct{}
}

func (a slowInfo) Info(ctx context.Context) (health.AgentInfo, error) {
	close(a.started)
	select {
	case <-a.resume:
		return a.Agent.Info(ctx)
	case <-ctx.Done():
		return health.AgentInfo{}, ctx.Err()
	}
}

func TestLateStatusCannotReplaceNewerConnectionHistory(t *testing.T) {
	r := newRig(t, rigOptions{})
	conn := r.agents.State()
	old := slowInfo{r.fake, make(chan struct{}), make(chan struct{})}
	r.agents.set(conn, old)
	done := make(chan struct{})
	go func() { r.svc.Status(t.Context()); close(done) }()
	<-old.started
	next := porttest.NewAgent()
	next.SetInfo(health.AgentInfo{Version: "v2.0.0"}, nil)
	conn.Since = r.clock.add(time.Minute)
	r.agents.set(conn, next)
	r.svc.Status(t.Context())
	close(old.resume)
	<-done
	r.agents.set(health.Connection{State: health.ConnReconnecting, Socket: socket, Since: r.clock.add(time.Minute)}, nil)
	report, err := r.svc.Report(t.Context())
	if err != nil || report.Agent.Version != "Tetragon 2.0.0" || !report.Agent.ConnectedSince.Equal(conn.Since) {
		t.Fatalf("last connected agent = %q since %v, err=%v", report.Agent.Version, report.Agent.ConnectedSince, err)
	}
}

type pausedLossStore struct {
	port.UnitOfWork
	resume <-chan struct{}
}

func (s *pausedLossStore) Do(ctx context.Context, fn func(port.Repos) error) error {
	if s.resume != nil {
		select {
		case <-s.resume:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return s.UnitOfWork.Do(ctx, fn)
}

func TestConcurrentSamplesCountEachLossOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, rigOptions{})
		store := &pausedLossStore{UnitOfWork: r.store}
		s := healths.New(r.agents, store, view.New(store), healths.Options{Clock: r.clock.Now})
		s.Sample(t.Context())
		r.fake.SetStream(health.Stream{Refused: 7})
		resume := make(chan struct{})
		store.resume = resume
		for range 2 {
			go s.Sample(t.Context())
		}
		synctest.Wait()
		close(resume)
		synctest.Wait()
		if es := r.losses(t); len(es) != 1 || es[0].Lost != 7 {
			t.Fatalf("the same seven refused entries were counted more than once: %+v", es)
		}
	})
}
