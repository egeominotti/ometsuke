package docker

import (
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// failsNotFound fails the test unless err is an error that is not
// errs.ErrNotFound, which ingest would settle as an unknown container.
func failsNotFound(t *testing.T, err error) {
	t.Helper()
	if err == nil || errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("Lookup = %v, want an error that is not ErrNotFound", err)
	}
}

func warnings(logs interface{ String() string }) int {
	return strings.Count(logs.String(), "level=WARN")
}

func TestA500IsAFailureKeptFor30Seconds(t *testing.T) {
	f := checkout()
	f.status = http.StatusInternalServerError
	d, c, logs := serve(t, f)
	for range 3 {
		_, err := d.Lookup(t.Context(), prefix)
		failsNotFound(t, err)
		c.advance(14 * time.Second)
	}
	if n := f.times(prefix); n != 1 {
		t.Fatalf("Docker was asked %d times within 30 s, want once", n)
	}
	if n := warnings(logs); n != 1 {
		t.Errorf("%d warnings, want one, not one per kept failure:\n%s", n, logs)
	}
	if _, err := d.Lookup(t.Context(), absent); err == nil || f.times(absent) != 1 {
		t.Errorf("another ID: %v, asked %d times; want it asked on its own", err, f.times(absent))
	}
	c.advance(2 * time.Second)
	f.set(func(f *fakeDocker) { f.status = 0 })
	if _, err := d.Lookup(t.Context(), prefix); err != nil || f.times(prefix) != 2 {
		t.Errorf("after 30 s: Lookup = %v, asked %d times; want asked again and found", err, f.times(prefix))
	}
}

func TestADockerThatCannotBeReachedFailsFastForEveryID(t *testing.T) {
	sock := filepath.Join(socketDir(t), "docker.sock")
	d, c, logs := newDirectory(t, "unix://"+sock)
	_, err := d.Lookup(t.Context(), prefix)
	failsNotFound(t, err)
	if !strings.Contains(err.Error(), "no Docker socket at "+sock) {
		t.Errorf("err = %v, want it to say there is no socket", err)
	}
	f := checkout()
	serveAt(t, f, sock) // Docker comes back
	c.advance(29 * time.Second)
	for _, id := range []ledger.ContainerID{prefix, absent, "abc"} {
		_, err := d.Lookup(t.Context(), id)
		failsNotFound(t, err)
	}
	if n := f.requests(); n != 0 {
		t.Fatalf("Docker was asked %d times while it was down, want none", n)
	}
	if n := warnings(logs); n != 1 {
		t.Errorf("%d warnings, want one:\n%s", n, logs)
	}
	c.advance(2 * time.Second)
	if got, err := d.Lookup(t.Context(), prefix); err != nil || got.Name != "checkout-api" {
		t.Errorf("after 30 s: Lookup = %+v, %v; want Docker asked again", got, err)
	}
}

func TestASlowDockerTimesOutAndIsDown(t *testing.T) {
	f := checkout()
	f.delay = 300 * time.Millisecond
	d, _, _ := serve(t, f)
	d.timeout = 50 * time.Millisecond
	_, err := d.Lookup(t.Context(), prefix)
	if !errors.Is(err, context.DeadlineExceeded) || errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("Lookup = %v, want the deadline", err)
	}
	start := time.Now()
	_, err = d.Lookup(t.Context(), absent)
	failsNotFound(t, err)
	if took := time.Since(start); took > 25*time.Millisecond || f.times(absent) != 0 {
		t.Errorf("another ID took %v and asked %d times, want it to fail at once", took, f.times(absent))
	}
}

func TestTheCallersOwnEndIsNotKept(t *testing.T) {
	f := checkout()
	f.delay = 200 * time.Millisecond
	d, _, logs := serve(t, f)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	if _, err := d.Lookup(ctx, prefix); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Lookup = %v, want the caller's deadline", err)
	}
	gone, stop := context.WithCancel(t.Context())
	stop()
	if _, err := d.Lookup(gone, prefix); !errors.Is(err, context.Canceled) {
		t.Fatalf("Lookup = %v, want context.Canceled", err)
	}
	f.set(func(f *fakeDocker) { f.delay = 0 })
	if got, err := d.Lookup(t.Context(), prefix); err != nil || got.Name != "checkout-api" {
		t.Errorf("Lookup = %+v, %v; want Docker asked again, as the caller ended the others", got, err)
	}
	if n := warnings(logs); n != 0 {
		t.Errorf("%d warnings for the caller's own end, want none:\n%s", n, logs)
	}
}

func TestFailuresAreLoggedOnceAMinute(t *testing.T) {
	f := checkout()
	f.status = http.StatusServiceUnavailable
	d, c, logs := serve(t, f)
	for _, id := range []ledger.ContainerID{"a1", "a2", "a3", "a4", "a5"} {
		failsNotFound(t, func() error { _, err := d.Lookup(t.Context(), id); return err }())
		c.advance(10 * time.Second)
	}
	if n := warnings(logs); n != 1 {
		t.Fatalf("%d warnings in 50 s, want 1:\n%s", n, logs)
	}
	c.advance(20 * time.Second)
	_, _ = d.Lookup(t.Context(), "a6")
	if n := warnings(logs); n != 2 {
		t.Fatalf("%d warnings after a minute, want 2:\n%s", n, logs)
	}
	if !strings.Contains(logs.String(), "suppressed=4") {
		t.Errorf("the second warning does not count the four it held back:\n%s", logs)
	}
}

func TestAnAnswerForAnotherContainerIsNotTaken(t *testing.T) {
	// Docker resolves a name before an ID prefix: a container named like
	// the prefix answers for it.
	impostor := container(strings.Repeat("f", 64), "/impostor", "x")
	f := &fakeDocker{containers: map[string]inspect{prefix: impostor, absent: impostor}}
	d, _, logs := serve(t, f)
	for _, id := range []ledger.ContainerID{prefix, absent} {
		if _, err := d.Lookup(t.Context(), id); !errors.Is(err, errs.ErrNotFound) {
			t.Fatalf("Lookup(%s) = %v, want ErrNotFound", id, err)
		}
	}
	if n := warnings(logs); n != 1 || !strings.Contains(logs.String(), "another container") {
		t.Errorf("%d warnings, want one about the answer for another container:\n%s", n, logs)
	}
}

func TestAnAnswerThatIsNotJSONIsAFailure(t *testing.T) {
	f := checkout()
	f.raw = []byte("<html>")
	d, _, _ := serve(t, f)
	_, err := d.Lookup(t.Context(), prefix)
	failsNotFound(t, err)
}

func TestAnAnswerTooLargeIsAFailureKept(t *testing.T) {
	f := checkout()
	f.raw = []byte(`{"Id":"` + full + `","Name":"/` + strings.Repeat("n", maxAnswer) + `"}`)
	d, _, _ := serve(t, f)
	for range 2 {
		_, err := d.Lookup(t.Context(), prefix)
		failsNotFound(t, err)
		if !strings.Contains(err.Error(), "answer too large") {
			t.Fatalf("err = %v, want it to say the answer is too large", err)
		}
	}
	if n := f.times(prefix); n != 1 {
		t.Errorf("Docker was asked %d times, want the failure kept", n)
	}
}
