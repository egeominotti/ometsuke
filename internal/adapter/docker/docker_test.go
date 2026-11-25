package docker

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestDirectoryMeetsContract(t *testing.T) {
	d, _, _ := serve(t, checkout())
	known := ledger.Container{ID: prefix, Name: "checkout-api", Image: "nginx:1.27"}
	porttest.RunContainerDirectoryContract(t, d, known, absent)
}

func TestTheNameLosesItsLeadingSlashAndKeepsTheIDAskedFor(t *testing.T) {
	d, _, _ := serve(t, checkout())
	got, err := d.Lookup(t.Context(), prefix)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "checkout-api" || got.ID != prefix || got.Image != "nginx:1.27" {
		t.Errorf("Lookup = %+v, want checkout-api, nginx:1.27, under the 31 characters asked for", got)
	}
}

func TestAFoundContainerIsAskedOnce(t *testing.T) {
	f := checkout()
	d, c, _ := serve(t, f)
	for range 3 {
		if _, err := d.Lookup(t.Context(), prefix); err != nil {
			t.Fatal(err)
		}
		c.advance(time.Hour)
	}
	if n := f.times(prefix); n != 1 {
		t.Errorf("Docker was asked %d times, want once", n)
	}
}

func TestAMissIsNotAskedAgainWithin30Seconds(t *testing.T) {
	f := checkout()
	d, c, _ := serve(t, f)
	for range 2 {
		if _, err := d.Lookup(t.Context(), absent); !errors.Is(err, errs.ErrNotFound) {
			t.Fatalf("Lookup = %v, want ErrNotFound", err)
		}
		c.advance(29 * time.Second)
	}
	if n := f.times(absent); n != 1 {
		t.Fatalf("Docker was asked %d times within 30 s, want once", n)
	}
	c.advance(2 * time.Second)
	if _, err := d.Lookup(t.Context(), absent); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("Lookup = %v, want ErrNotFound", err)
	}
	if n := f.times(absent); n != 2 {
		t.Errorf("Docker was asked %d times after 30 s, want twice", n)
	}
}

func TestA500IsAnErrorThatIsNotNotFound(t *testing.T) {
	f := checkout()
	f.status = http.StatusInternalServerError
	d, _, _ := serve(t, f)
	for range 2 {
		_, err := d.Lookup(t.Context(), prefix)
		if err == nil || errors.Is(err, errs.ErrNotFound) {
			t.Fatalf("Lookup = %v, want an error that is not ErrNotFound", err)
		}
	}
	if n := f.times(prefix); n != 2 {
		t.Errorf("Docker was asked %d times, want a failure not to be kept", n)
	}
}

func TestARefusedConnectionIsAnErrorThatIsNotNotFound(t *testing.T) {
	d, _, _ := newDirectory(t, "unix://"+filepath.Join(socketDir(t), "none.sock"))
	_, err := d.Lookup(t.Context(), prefix)
	if err == nil || errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("Lookup = %v, want an error that is not ErrNotFound", err)
	}
}

func TestFailuresAreLoggedOnceAMinute(t *testing.T) {
	f := checkout()
	f.status = http.StatusServiceUnavailable
	d, c, logs := serve(t, f)
	for range 5 {
		_, _ = d.Lookup(t.Context(), prefix)
		c.advance(10 * time.Second)
	}
	if n := strings.Count(logs.String(), "level=WARN"); n != 1 {
		t.Fatalf("%d warnings in 50 s, want 1:\n%s", n, logs)
	}
	c.advance(20 * time.Second)
	_, _ = d.Lookup(t.Context(), prefix)
	if n := strings.Count(logs.String(), "level=WARN"); n != 2 {
		t.Fatalf("%d warnings after a minute, want 2:\n%s", n, logs)
	}
	if !strings.Contains(logs.String(), "suppressed=4") {
		t.Errorf("the second warning does not count the four it held back:\n%s", logs)
	}
}

func TestASlowDockerTimesOut(t *testing.T) {
	f := checkout()
	f.delay = 300 * time.Millisecond
	d, _, _ := serve(t, f)
	d.timeout = 50 * time.Millisecond
	_, err := d.Lookup(t.Context(), prefix)
	if !errors.Is(err, context.DeadlineExceeded) || errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("Lookup = %v, want the deadline", err)
	}
}

func TestControlCharactersInANameComeBackUnchanged(t *testing.T) {
	name := "evil\x1b[31mred\x07‮"
	f := &fakeDocker{containers: map[string]inspect{prefix: container(full, "/"+name, "x")}}
	d, _, _ := serve(t, f)
	got, err := d.Lookup(t.Context(), prefix)
	if err != nil || got.Name != name {
		t.Fatalf("Lookup = %+v, %v; want the name %q as Docker sent it", got, err, name)
	}
}

func TestAnIDThatIsNotHexIsNotAsked(t *testing.T) {
	f := checkout()
	d, _, _ := serve(t, f)
	for _, id := range []ledger.ContainerID{"checkout-api", "../../images/json", prefix + "/x", "ABCDEF", ledger.ContainerID(strings.Repeat("a", 65))} {
		if _, err := d.Lookup(t.Context(), id); !errors.Is(err, errs.ErrNotFound) {
			t.Errorf("Lookup(%q) = %v, want ErrNotFound", id, err)
		}
	}
	if len(f.methods) != 0 {
		t.Errorf("Docker was asked %d times, want never", len(f.methods))
	}
}

func TestAnAnswerForAnotherContainerIsNotTaken(t *testing.T) {
	// Docker resolves a name before an ID prefix: a container named like
	// the prefix answers for it.
	f := &fakeDocker{containers: map[string]inspect{prefix: container(strings.Repeat("f", 64), "/impostor", "x")}}
	d, _, logs := serve(t, f)
	if _, err := d.Lookup(t.Context(), prefix); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("Lookup = %v, want ErrNotFound", err)
	}
	if !strings.Contains(logs.String(), "level=WARN") {
		t.Errorf("no warning about the answer for another container:\n%s", logs)
	}
}

func TestAnAnswerThatIsNotJSONIsAnError(t *testing.T) {
	sock := filepath.Join(socketDir(t), "docker.sock")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html>"))
	}))
	srv.Listener = ln
	srv.Start()
	t.Cleanup(srv.Close)
	d, _, _ := newDirectory(t, "unix://"+sock)
	if _, err := d.Lookup(t.Context(), prefix); err == nil || errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("Lookup = %v, want an error that is not ErrNotFound", err)
	}
}

func TestTheFoundCacheIsEmptiedWhenFull(t *testing.T) {
	f := &fakeDocker{containers: map[string]inspect{}}
	ids := []string{"a1", "b2", "c3", "d4"}
	for _, id := range ids {
		f.containers[id] = container(id+strings.Repeat("0", 62), "/"+id, "x")
	}
	d, _, _ := serve(t, f)
	d.limit = 3
	for _, id := range ids {
		if _, err := d.Lookup(t.Context(), ledger.ContainerID(id)); err != nil {
			t.Fatal(err)
		}
	}
	if n := d.cached(); n != 1 {
		t.Fatalf("%d containers kept, want the map emptied when full and the fourth kept", n)
	}
	if _, err := d.Lookup(t.Context(), "a1"); err != nil || f.times("a1") != 2 {
		t.Errorf("a1 asked %d times (%v), want again after the map was emptied", f.times("a1"), err)
	}
}

func TestTheMissCacheIsBounded(t *testing.T) {
	d, _, _ := serve(t, checkout())
	d.limit = 3
	for _, id := range []ledger.ContainerID{"e1", "e2", "e3", "e4", "e5"} {
		_, _ = d.Lookup(t.Context(), id)
	}
	if n := d.missing(); n > 3 {
		t.Errorf("%d misses kept, want at most 3", n)
	}
}

func TestOnlyGetIsEverSent(t *testing.T) {
	f := checkout()
	d, c, _ := serve(t, f)
	_, _ = d.Lookup(t.Context(), prefix)
	_, _ = d.Lookup(t.Context(), absent)
	c.advance(time.Minute)
	_, _ = d.Lookup(t.Context(), absent)
	f.status = http.StatusInternalServerError
	_, _ = d.Lookup(t.Context(), "abcdef")
	if len(f.methods) != 4 {
		t.Fatalf("Docker was asked %d times, want 4", len(f.methods))
	}
	for _, m := range f.methods {
		if m != http.MethodGet {
			t.Errorf("%s sent, want GET only", m)
		}
	}
}

func TestACancelledContextIsAnError(t *testing.T) {
	d, _, _ := serve(t, checkout())
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := d.Lookup(ctx, prefix); !errors.Is(err, context.Canceled) {
		t.Fatalf("Lookup = %v, want context.Canceled", err)
	}
}
