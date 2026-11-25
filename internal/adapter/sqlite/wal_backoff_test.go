package sqlite

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
)

// openLogged opens a store whose log records are counted by level.
func openLogged(t *testing.T) (*Store, *levels) {
	t.Helper()
	logs := &levels{n: map[slog.Level]int{}}
	s, err := Open(filepath.Join(t.TempDir(), "ometsuke.db"), slog.New(logs))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s, logs
}

// TestCheckpointGiveUpsLogAtDebugUntilTheyRepeat: a checkpoint that gives
// up on a bounded wait is expected now and then (a nested unit of work, a
// slow read), so it is logged at debug level; only warnAfter of them in a
// row warn, once, and the success after a warning says so once.
func TestCheckpointGiveUpsLogAtDebugUntilTheyRepeat(t *testing.T) {
	s, logs := openLogged(t)
	k := s.wal
	for i := 1; i < k.warnAfter; i++ {
		k.settle([]error{errDrain, errWriter}[i%2])
	}
	if w := logs.count(slog.LevelWarn); w != 0 {
		t.Fatalf("%d give-ups in a row logged %d warnings, want none", k.warnAfter-1, w)
	}
	k.settle(nil)
	if i := logs.count(slog.LevelInfo); i != 0 {
		t.Fatalf("a success after give-ups that warned of nothing logged %d infos, want none", i)
	}
	for range k.warnAfter + 3 {
		k.settle(errDrain)
	}
	if w := logs.count(slog.LevelWarn); w != 1 {
		t.Fatalf("%d give-ups in a row logged %d warnings, want 1", k.warnAfter+3, w)
	}
	k.settle(nil)
	if i := logs.count(slog.LevelInfo); i != 1 {
		t.Fatalf("the success after a warning logged %d infos, want 1", i)
	}
}

// TestOtherCheckpointFailuresWarnAtOnce: a failure that is not a give-up,
// such as an I/O error, warns at its first occurrence.
func TestOtherCheckpointFailuresWarnAtOnce(t *testing.T) {
	s, logs := openLogged(t)
	s.wal.settle(errors.New("disk I/O error"))
	s.wal.settle(errors.New("disk I/O error"))
	if w := logs.count(slog.LevelWarn); w != 1 {
		t.Fatalf("two I/O failures logged %d warnings, want 1", w)
	}
}

// TestQueuedCheckpointWaitsForTheBackoff asks for a second checkpoint
// while the first waits for a read that does not end: once the first
// gives up, the queued request must not run before the backoff ends.
func TestQueuedCheckpointWaitsForTheBackoff(t *testing.T) {
	s, _ := openLogged(t)
	s.wal.drain = 100 * time.Millisecond
	ctx := context.Background()
	reading, release := make(chan struct{}), make(chan struct{})
	held := make(chan error, 1)
	go func() {
		held <- s.Read(ctx, func(port.Repos) error { close(reading); <-release; return nil })
	}()
	<-reading
	askCheckpoint(s)
	waitFor(t, func() bool { return s.wal.attempts.Load() == 1 })
	askCheckpoint(s) // queued while the first waits for the read
	time.Sleep(400 * time.Millisecond)
	if n := s.wal.attempts.Load(); n != 1 {
		t.Errorf("%d checkpoints tried within the first backoff of %v, want 1", n, firstBackoff)
	}
	close(release)
	if err := <-held; err != nil {
		t.Fatal(err)
	}
}
