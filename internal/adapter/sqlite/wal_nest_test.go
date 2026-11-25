package sqlite

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func listContainersOf(r port.Repos) error {
	_, err := r.Containers().List(context.Background())
	return err
}

// within fails the test unless fn returns within d, and returns its error.
func within(t *testing.T, d time.Duration, what string, fn func() error) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- fn() }()
	select {
	case err := <-done:
		return err
	case <-time.After(d):
		t.Fatalf("%s did not return within %v: a deadlock", what, d)
		return nil
	}
}

// askCheckpoint asks for a checkpoint as a commit over the limit does.
func askCheckpoint(s *Store) { s.wal.request <- struct{}{} }

// The nestings of units of work, each with a checkpoint asked for in the
// middle, while the outer unit holds what the checkpoint needs: none may
// wait on itself.
func TestNestedUnitsOfWorkWithACheckpointPending(t *testing.T) {
	ctx := context.Background()
	cases := map[string]func(s *Store) error{
		"Read inside Do": func(s *Store) error {
			return s.Do(ctx, func(port.Repos) error {
				askCheckpoint(s)
				time.Sleep(50 * time.Millisecond) // the checkpoint closes the gate and waits for the writer
				return s.Read(ctx, listContainersOf)
			})
		},
		"Do inside Read": func(s *Store) error {
			return s.Read(ctx, func(r port.Repos) error {
				if err := listContainersOf(r); err != nil {
					return err
				}
				askCheckpoint(s)
				time.Sleep(50 * time.Millisecond) // the checkpoint waits for this read
				return s.Do(ctx, listContainersOf)
			})
		},
		"Read inside Read": func(s *Store) error {
			return s.Read(ctx, func(r port.Repos) error {
				askCheckpoint(s)
				time.Sleep(50 * time.Millisecond)
				return s.Read(ctx, listContainersOf)
			})
		},
	}
	for name, run := range cases {
		t.Run(name, func(t *testing.T) {
			s := openInternal(t)
			if err := within(t, 5*time.Second, name, func() error { return run(s) }); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// TestReadGivesUpAtTheGateWhenItsContextEnds closes the gate for a second
// and reads with a 50 ms deadline.
func TestReadGivesUpAtTheGateWhenItsContextEnds(t *testing.T) {
	s := openInternal(t)
	if !s.wal.gate.close(time.Second) {
		t.Fatal("the gate of an idle store did not close")
	}
	defer s.wal.gate.open()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	err := s.Read(ctx, listContainersOf)
	if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) > 500*time.Millisecond {
		t.Fatalf("Read = %v after %v, want the deadline at about 50 ms", err, time.Since(start))
	}
}

// levels counts the records a logger receives, by level.
type levels struct {
	mu sync.Mutex
	n  map[slog.Level]int
}

func (l *levels) Enabled(context.Context, slog.Level) bool { return true }
func (l *levels) WithAttrs([]slog.Attr) slog.Handler       { return l }
func (l *levels) WithGroup(string) slog.Handler            { return l }
func (l *levels) Handle(_ context.Context, r slog.Record) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.n[r.Level]++
	return nil
}

func (l *levels) count(level slog.Level) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.n[level]
}

// TestFailingCheckpointsBackOffAndLogOnce makes every commit ask for a
// checkpoint and holds a read open past the drain bound, so checkpoints
// fail: the first failure is logged once, as a warning, and the commits
// that follow during the backoff ask for none. Once the read ends, the
// next checkpoint after the backoff works and says so once.
func TestFailingCheckpointsBackOffAndLogOnce(t *testing.T) {
	logs := &levels{n: map[slog.Level]int{}}
	s, err := Open(filepath.Join(t.TempDir(), "ometsuke.db"), slog.New(logs))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.wal.atSize, s.wal.drain = 1, 20*time.Millisecond
	ctx := context.Background()
	put := func(i int) {
		t.Helper()
		err := s.Do(ctx, func(r port.Repos) error {
			return r.Containers().Put(ctx, ledger.Container{ID: ledger.ContainerID(string(rune('a' + i)))})
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	reading, release := make(chan struct{}), make(chan struct{})
	held := make(chan error, 1)
	go func() {
		held <- s.Read(ctx, func(port.Repos) error { close(reading); <-release; return nil })
	}()
	<-reading
	put(0)
	waitFor(t, func() bool { return s.wal.attempts.Load() == 1 && logs.count(slog.LevelWarn) == 1 })
	for i := 1; i < 10; i++ {
		put(i)
	}
	time.Sleep(50 * time.Millisecond)
	if n := s.wal.attempts.Load(); n != 1 {
		t.Fatalf("%d checkpoints tried during the backoff, want 1", n)
	}
	close(release)
	if err := <-held; err != nil {
		t.Fatal(err)
	}
	time.Sleep(firstBackoff)
	put(10)
	waitFor(t, func() bool { return s.wal.checkpoints.Load() == 1 })
	if w, i := logs.count(slog.LevelWarn), logs.count(slog.LevelInfo); w != 1 || i != 1 {
		t.Fatalf("logged %d warnings and %d infos, want 1 and 1", w, i)
	}
}

func waitFor(t *testing.T, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); !ok(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("condition not met within 5 s")
		}
	}
}

// TestCloseDuringACheckpoint closes the store while a checkpoint waits
// for a read in flight.
func TestCloseDuringACheckpoint(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "ometsuke.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	reading, release := make(chan struct{}), make(chan struct{})
	held := make(chan error, 1)
	go func() {
		held <- s.Read(ctx, func(r port.Repos) error { close(reading); <-release; return listContainersOf(r) })
	}()
	<-reading
	askCheckpoint(s)
	time.Sleep(20 * time.Millisecond)
	go func() { time.Sleep(50 * time.Millisecond); close(release) }()
	if err := within(t, 5*time.Second, "Close", s.Close); err != nil {
		t.Fatal(err)
	}
	if err := <-held; err != nil {
		t.Logf("the read in flight ended with %v", err)
	}
}
