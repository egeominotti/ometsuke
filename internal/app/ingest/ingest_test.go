package ingest_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/ingest"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

var (
	base    = time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	errBoom = errors.New("boom")
)

// trio is exec A, exec B (child of A), and exit A, all in container c1.
func trio(t *testing.T) []ledger.Entry {
	t.Helper()
	return []ledger.Entry{
		porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "A", Binary: "/bin/sh", Container: "c1", At: base}),
		porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "B", Parent: "A", Binary: "/bin/ls", Container: "c1", At: base.Add(time.Second)}),
		porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExit, Exec: "A", Container: "c1", At: base.Add(2 * time.Second), ExitSignal: "SIGTERM"}),
	}
}

func fourIn(t *testing.T, c ledger.ContainerID) []ledger.Entry {
	t.Helper()
	var es []ledger.Entry
	for i, id := range []ledger.ExecID{"w", "x", "y", "z"} {
		es = append(es, porttest.MakeEntry(t, porttest.Spec{
			Kind: ledger.KindExec, Exec: id, Binary: "/bin/true", Container: c,
			At: base.Add(time.Duration(i) * time.Second),
		}))
	}
	return es
}

type rig struct {
	uow  port.UnitOfWork
	rec  *porttest.Recorder
	dir  *porttest.Containers
	conf ingest.Config
}

func newRig(batch int) *rig {
	return &rig{
		uow:  porttest.NewStore(),
		rec:  &porttest.Recorder{},
		dir:  &porttest.Containers{Known: map[ledger.ContainerID]ledger.Container{"c1": {ID: "c1", Name: "web", Image: "nginx"}}},
		conf: ingest.Config{BatchSize: batch, FlushEvery: time.Hour},
	}
}

func (r *rig) service(src port.EventSource) *ingest.Service {
	return ingest.New(src, r.dir, r.uow, r.rec, r.conf, slog.New(slog.DiscardHandler))
}

func (r *rig) list(t *testing.T) []ledger.Entry {
	t.Helper()
	var out []ledger.Entry
	err := r.uow.Do(context.Background(), func(rp port.Repos) error {
		page, err := rp.Entries().List(context.Background(), ledger.Query{Limit: ledger.MaxLimit})
		out = page.Entries
		return err
	})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	return out
}

func (r *rig) container(t *testing.T, id ledger.ContainerID) (ledger.Container, error) {
	t.Helper()
	var c ledger.Container
	err := r.uow.Do(context.Background(), func(rp port.Repos) (err error) {
		c, err = rp.Containers().Get(context.Background(), id)
		return err
	})
	return c, err
}

func TestIngestStoresAndPublishesInOrder(t *testing.T) {
	r, es := newRig(2), trio(t)
	if err := r.service(porttest.Source(es...)).Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := r.list(t); len(got) != 3 {
		t.Fatalf("List = %d entries, want 3", len(got))
	}
	pub := r.rec.Entries()
	if len(pub) != 3 {
		t.Fatalf("published %d entries, want 3", len(pub))
	}
	for i := range es {
		if pub[i].ID != es[i].ID {
			t.Errorf("published[%d] = %s, want %s", i, pub[i].ID, es[i].ID)
		}
	}
}

func TestIngestPublishesOnlyNewEntries(t *testing.T) {
	r, es := newRig(2), trio(t)
	if err := r.service(porttest.Source(es[0])).Run(context.Background()); err != nil {
		t.Fatalf("first Run: %v", err)
	}
	r.rec = &porttest.Recorder{}
	if err := r.service(porttest.Source(es...)).Run(context.Background()); err != nil {
		t.Fatalf("second Run: %v", err)
	}
	pub := r.rec.Entries()
	if len(pub) != 2 || pub[0].ID != es[1].ID || pub[1].ID != es[2].ID {
		t.Fatalf("second run published %d entries, want only the 2 new ones", len(pub))
	}
	if got := r.list(t); len(got) != 3 {
		t.Errorf("List = %d entries, want 3", len(got))
	}
}

func TestIngestCountsWhatItStored(t *testing.T) {
	r, es := newRig(2), trio(t)
	svc := r.service(porttest.Source(append(es, es[0])...))
	if err := svc.Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := svc.Stored(); got != 3 {
		t.Errorf("Stored = %d, want 3: the repeated entry is not counted", got)
	}
}

func TestIngestMergesProcesses(t *testing.T) {
	r, es := newRig(2), trio(t)
	if err := r.service(porttest.Source(es...)).Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	var p ledger.Process
	err := r.uow.Do(context.Background(), func(rp port.Repos) (err error) {
		p, err = rp.Processes().Get(context.Background(), "A")
		return err
	})
	if err != nil {
		t.Fatalf("Processes().Get: %v", err)
	}
	if p.Binary != "/bin/sh" || !p.Exited.Equal(es[2].At) || p.ExitSignal != "SIGTERM" {
		t.Errorf("process = binary %q exited %v signal %q", p.Binary, p.Exited, p.ExitSignal)
	}
}

func TestIngestLooksUpEachContainerOnce(t *testing.T) {
	r := newRig(2)
	if err := r.service(porttest.Source(fourIn(t, "c1")...)).Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if r.dir.Lookups != 1 {
		t.Errorf("Lookups = %d, want 1", r.dir.Lookups)
	}
	c, err := r.container(t, "c1")
	if err != nil || c.Name != "web" {
		t.Errorf("container = %+v, %v, want name web", c, err)
	}
}

func TestIngestSettlesUnknownContainerWithoutStoringIt(t *testing.T) {
	r := newRig(2)
	if err := r.service(porttest.Source(fourIn(t, "c2")...)).Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if r.dir.Lookups != 1 {
		t.Errorf("Lookups = %d, want 1", r.dir.Lookups)
	}
	if c, err := r.container(t, "c2"); !errors.Is(err, errs.ErrNotFound) {
		t.Errorf("container = %+v, %v, want ErrNotFound", c, err)
	}
}

func TestIngestKeepsAStoredContainerTheDirectoryForgot(t *testing.T) {
	r, es := newRig(2), fourIn(t, "c1")
	if err := r.service(porttest.Source(es[:2]...)).Run(context.Background()); err != nil {
		t.Fatalf("first Run: %v", err)
	}
	r.dir.Known = nil
	if err := r.service(porttest.Source(es[2:]...)).Run(context.Background()); err != nil {
		t.Fatalf("second Run: %v", err)
	}
	c, err := r.container(t, "c1")
	if err != nil || c.Name != "web" {
		t.Errorf("container = %+v, %v, want it to keep the name web", c, err)
	}
}

func TestIngestRetriesFailedLookup(t *testing.T) {
	r := newRig(2)
	r.dir.Err = errBoom
	if err := r.service(porttest.Source(fourIn(t, "c2")...)).Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := r.list(t); len(got) != 4 {
		t.Errorf("List = %d entries, want 4", len(got))
	}
	if _, err := r.container(t, "c2"); err == nil {
		t.Error("container c2 stored after a failed lookup")
	}
	if r.dir.Lookups != 2 {
		t.Errorf("Lookups = %d, want 2", r.dir.Lookups)
	}
}

func TestIngestSkipsLookupOfEmptyContainer(t *testing.T) {
	r := newRig(2)
	if err := r.service(porttest.Source(fourIn(t, "")...)).Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if r.dir.Lookups != 0 {
		t.Errorf("Lookups = %d, want 0", r.dir.Lookups)
	}
}

func TestIngestFlushesOnTimer(t *testing.T) {
	r := newRig(100)
	r.conf.FlushEvery = 10 * time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	src := porttest.HoldingSource(trio(t)[0])
	go func() { done <- r.service(src).Run(ctx) }()
	deadline := time.Now().Add(time.Second)
	for len(r.list(t)) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("entry not stored within 1s")
		}
		time.Sleep(5 * time.Millisecond)
	}
	select {
	case err := <-done:
		t.Fatalf("Run returned early: %v", err)
	default:
	}
	cancel()
	<-done
}

func TestIngestReturnsSourceError(t *testing.T) {
	r, es := newRig(100), trio(t)
	err := r.service(porttest.FailingSource(errBoom, es[0])).Run(context.Background())
	if !errors.Is(err, errBoom) || !errors.Is(err, ingest.ErrSource) || errors.Is(err, ingest.ErrStore) {
		t.Fatalf("Run = %v, want errBoom marked as the source's", err)
	}
	if got := r.list(t); len(got) != 1 {
		t.Errorf("List = %d entries, want 1", len(got))
	}
}

func TestIngestFlushesOnCancel(t *testing.T) {
	r := newRig(100)
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)
	err := r.service(porttest.HoldingSource(trio(t)[0])).Run(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run = %v, want context.Canceled", err)
	}
	if got := r.list(t); len(got) != 1 {
		t.Errorf("List = %d entries, want 1", len(got))
	}
}

// TestIngestCancelNeverLosesTheHeldBatch cancels a run while the reader is
// still feeding it and the ticker is firing. The store refuses a done context
// like a real transaction, so any flush that still used the cancelled context
// would fail with a wrapped error instead of the plain cancellation.
func TestIngestCancelNeverLosesTheHeldBatch(t *testing.T) {
	var es []ledger.Entry
	for i := range 400 {
		es = append(es, porttest.MakeEntry(t, porttest.Spec{
			Kind: ledger.KindExec, Exec: ledger.ExecID(fmt.Sprintf("x%d", i)), Binary: "/bin/true",
			At: base.Add(time.Duration(i) * time.Second),
		}))
	}
	for i := range 200 {
		r := newRig(3)
		r.conf.FlushEvery = time.Millisecond
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan error, 1)
		src := porttest.HoldingSource(es...)
		go func() { done <- r.service(src).Run(ctx) }()
		time.Sleep(time.Duration(i%5) * 200 * time.Microsecond)
		cancel()
		if err := <-done; err != context.Canceled {
			t.Fatalf("run %d: Run = %v, want exactly context.Canceled", i, err)
		}
		if stored, published := len(r.list(t)), len(r.rec.Entries()); stored != published {
			t.Fatalf("run %d: %d entries stored but %d published", i, stored, published)
		}
	}
}
