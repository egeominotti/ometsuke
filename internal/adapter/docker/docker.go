// Package docker names the containers Tetragon reports, from the Docker
// Engine API over Docker's Unix socket. Tetragon reports the first 31
// characters of a container's ID; Docker resolves such a prefix in
// GET /containers/{id}/json, as the lab test checks.
//
// Docker's socket can start containers. This adapter only ever sends GET.
package docker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

const (
	// requestTimeout bounds each request to Docker.
	requestTimeout = 2 * time.Second
	// keepFor is how long a miss or a failure stands before Docker is
	// asked again.
	keepFor = 30 * time.Second
	// cacheLimit bounds each cache; a full one is emptied.
	cacheLimit = 4096
	// warnEvery is the shortest time between two warnings.
	warnEvery = time.Minute
)

// failure is a lookup that failed, and until when it stands.
type failure struct {
	until time.Time
	err   error
}

// Directory is a port.ContainerDirectory backed by Docker. Use it through
// the pointer New returns; it is safe for concurrent use.
//
// Ingest asks it on its own path, so a Docker that fails is not asked again
// for 30 s: one that cannot be reached (refused, missing, timed out) fails
// every lookup at once, and one that answers with an error fails that ID.
// The error kept is not errs.ErrNotFound, so the container is asked again
// later rather than settled as unknown.
type Directory struct {
	client  *http.Client
	path    string
	log     *slog.Logger
	now     func() time.Time
	timeout time.Duration
	limit   int

	mu     sync.Mutex
	found  map[ledger.ContainerID]ledger.Container // for the life of the process
	missed map[ledger.ContainerID]time.Time        // until when a miss stands
	failed map[ledger.ContainerID]failure          // answers that were errors
	down   failure                                 // Docker could not be reached
	warned time.Time                               // the last warning
	held   int                                     // warnings not logged since
}

// New returns a directory that asks the Docker daemon at socket, which is
// unix:// followed by an absolute path. It connects only when asked.
func New(socket string, log *slog.Logger) *Directory {
	path := strings.TrimPrefix(socket, "unix://")
	var dialer net.Dialer
	transport := &http.Transport{
		// Proxy stays nil: the request never leaves for an HTTP proxy.
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return dialer.DialContext(ctx, "unix", path)
		},
		MaxIdleConns:    2,
		IdleConnTimeout: 30 * time.Second,
	}
	return &Directory{
		client: &http.Client{
			Transport: transport,
			// Docker does not redirect; an answer that does is not followed.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		path:    path,
		log:     log,
		now:     time.Now,
		timeout: requestTimeout,
		limit:   cacheLimit,
		found:   map[ledger.ContainerID]ledger.Container{},
		missed:  map[ledger.ContainerID]time.Time{},
		failed:  map[ledger.ContainerID]failure{},
	}
}

// Lookup returns the container whose ID starts with id, under id as asked:
// Name without Docker's leading "/", and the image as it was named when the
// container was created, each cut to 256 bytes (see cut). Docker's text is
// otherwise returned unchanged; it is data. An ID Docker does not know, or
// that is not hexadecimal, gives errs.ErrNotFound. Any other failure gives
// an error that is not, kept for 30 s and warned of at most once a minute;
// a failure the caller's own context caused is neither kept nor logged.
func (d *Directory) Lookup(ctx context.Context, id ledger.ContainerID) (ledger.Container, error) {
	if !isHexID(id) {
		return ledger.Container{}, notFound(id)
	}
	if out, ok := d.kept(id, d.now()); ok {
		return out.c, out.err
	}
	out := d.inspect(ctx, id)
	done := d.now()
	d.mu.Lock()
	var warning []any
	switch err := out.err; {
	case err == nil:
		d.keepFound(out.c)
	case errors.Is(err, errs.ErrNotFound):
		keep(d.missed, d.limit, id, done.Add(keepFor), func(until time.Time) bool { return !done.Before(until) })
		delete(d.failed, id)
		if out.answered != "" {
			// Docker resolves a container's name before an ID prefix, so a
			// container named like the prefix answers for it.
			warning = d.warn(done, "Docker answered for another container; it is not taken as this one's name",
				"container", string(id), "answered", out.answered)
		}
	case ctx.Err() != nil:
		// The caller's own end: nothing is kept, nothing is logged.
	case out.unreachable:
		d.down = failure{until: done.Add(keepFor), err: err}
		warning = d.warn(done, "Docker cannot be reached; containers stay unnamed, and it is asked again in 30 s",
			"container", string(id), "err", err)
	default:
		keep(d.failed, d.limit, id, failure{until: done.Add(keepFor), err: err}, func(f failure) bool { return !done.Before(f.until) })
		warning = d.warn(done, "Docker did not name a container; it is asked again in 30 s",
			"container", string(id), "err", err)
	}
	d.mu.Unlock()
	if warning != nil {
		d.log.Warn(warning[0].(string), warning[1:]...)
	}
	return out.c, out.err
}

// kept answers from what an earlier lookup left: a container found, a miss
// or a failure that still stands. ok is false when Docker must be asked.
func (d *Directory) kept(id ledger.ContainerID, now time.Time) (outcome, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if c, ok := d.found[id]; ok {
		return outcome{c: c}, true
	}
	if until, ok := d.missed[id]; ok && now.Before(until) {
		return outcome{err: notFound(id)}, true
	}
	if now.Before(d.down.until) {
		return outcome{err: fmt.Errorf("container %q: Docker could not be reached less than 30 s ago: %w", id, d.down.err)}, true
	}
	if f, ok := d.failed[id]; ok && now.Before(f.until) {
		return outcome{err: fmt.Errorf("container %q: Docker failed less than 30 s ago: %w", id, f.err)}, true
	}
	return outcome{}, false
}

// keepFound keeps c for the life of the process; a full map is emptied.
func (d *Directory) keepFound(c ledger.Container) {
	if len(d.found) >= d.limit {
		clear(d.found)
	}
	d.found[c.ID] = c
	delete(d.missed, c.ID)
	delete(d.failed, c.ID)
}

// keep puts v under id in m. A full m first loses what has expired, and is
// emptied if that is not enough.
func keep[V any](m map[ledger.ContainerID]V, limit int, id ledger.ContainerID, v V, expired func(V) bool) {
	if len(m) >= limit {
		for k, old := range m {
			if expired(old) {
				delete(m, k)
			}
		}
		if len(m) >= limit {
			clear(m)
		}
	}
	m[id] = v
}

// warn decides, under d.mu, whether a warning is logged: not if one was
// less than a minute ago, and then it is counted. It returns the message
// and its attributes for the caller to log once d.mu is released, or nil.
func (d *Directory) warn(now time.Time, msg string, attrs ...any) []any {
	if !d.warned.IsZero() && now.Sub(d.warned) < warnEvery {
		d.held++
		return nil
	}
	held := d.held
	d.warned, d.held = now, 0
	return append(append([]any{msg}, attrs...), "suppressed", held)
}

func notFound(id ledger.ContainerID) error {
	return fmt.Errorf("container %q: %w", id, errs.ErrNotFound)
}
