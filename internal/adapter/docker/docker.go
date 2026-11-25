// Package docker names the containers Tetragon reports, from the Docker
// Engine API over Docker's Unix socket. Tetragon reports the first 31
// characters of a container's ID; Docker resolves such a prefix in
// GET /containers/{id}/json, as the lab test checks.
//
// Docker's socket can start containers. This adapter only ever sends GET.
package docker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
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
	// missFor is how long an ID Docker does not know is not asked again.
	missFor = 30 * time.Second
	// cacheLimit bounds each cache; a full one is emptied.
	cacheLimit = 4096
	// warnEvery is the shortest time between two warnings of a failure.
	warnEvery = time.Minute
	// maxAnswer bounds the inspect answer read.
	maxAnswer = 4 << 20
	// maxIDLength is the length of a full Docker container ID.
	maxIDLength = 64
)

// Directory is a port.ContainerDirectory backed by Docker. Use it through
// the pointer New returns; it is safe for concurrent use.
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
	warned time.Time                               // the last warning
	held   int                                     // failures not warned since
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
	}
}

// Lookup returns the container whose ID starts with id, under id as asked:
// Name without Docker's leading "/", and the image as it was named when
// the container was created. Docker's text is returned unchanged; it is
// data. An ID Docker does not know, or that is not hexadecimal, gives
// errs.ErrNotFound; any other failure gives an error that is not, and is
// logged at most once a minute.
func (d *Directory) Lookup(ctx context.Context, id ledger.ContainerID) (ledger.Container, error) {
	if !isHexID(id) {
		return ledger.Container{}, notFound(id)
	}
	now := d.now()
	d.mu.Lock()
	if c, ok := d.found[id]; ok {
		d.mu.Unlock()
		return c, nil
	}
	if until, ok := d.missed[id]; ok && now.Before(until) {
		d.mu.Unlock()
		return ledger.Container{}, notFound(id)
	}
	d.mu.Unlock()

	c, err := d.inspect(ctx, id)
	d.mu.Lock()
	defer d.mu.Unlock()
	switch {
	case err == nil:
		if len(d.found) >= d.limit {
			clear(d.found)
		}
		d.found[id] = c
		delete(d.missed, id)
	case errors.Is(err, errs.ErrNotFound):
		d.keepMiss(id, now)
	case ctx.Err() == nil:
		// A failure the caller's own end did not cause.
		d.warn(now, id, err)
	}
	return c, err
}

// keepMiss records that Docker did not know id at now. A full map first
// loses its expired misses, and is emptied if that is not enough.
func (d *Directory) keepMiss(id ledger.ContainerID, now time.Time) {
	if len(d.missed) >= d.limit {
		for k, until := range d.missed {
			if !now.Before(until) {
				delete(d.missed, k)
			}
		}
		if len(d.missed) >= d.limit {
			clear(d.missed)
		}
	}
	d.missed[id] = now.Add(missFor)
}

// warn logs err unless a warning was logged less than a minute ago, and
// counts the failures it held back.
func (d *Directory) warn(now time.Time, id ledger.ContainerID, err error) {
	if !d.warned.IsZero() && now.Sub(d.warned) < warnEvery {
		d.held++
		return
	}
	d.log.Warn("Docker did not name a container; it stays unnamed until Docker answers",
		"container", string(id), "err", err, "suppressed", d.held)
	d.warned, d.held = now, 0
}

// inspect asks Docker for the container id names.
func (d *Directory) inspect(ctx context.Context, id ledger.ContainerID) (ledger.Container, error) {
	ctx, cancel := context.WithTimeout(ctx, d.timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://docker/containers/"+string(id)+"/json", nil)
	if err != nil {
		return ledger.Container{}, fmt.Errorf("docker: inspect container %s: %w", id, err)
	}
	resp, err := d.client.Do(req)
	if err != nil {
		return ledger.Container{}, fmt.Errorf("docker: inspect container %s: %s%w", id, d.advice(err), err)
	}
	defer resp.Body.Close()
	body := io.LimitReader(resp.Body, maxAnswer)
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		_, _ = io.Copy(io.Discard, body)
		return ledger.Container{}, notFound(id)
	default:
		return ledger.Container{}, fmt.Errorf("docker: inspect container %s: %s%s", id, resp.Status, message(body))
	}
	var answer struct {
		ID     string `json:"Id"`
		Name   string `json:"Name"`
		Config struct {
			Image string `json:"Image"`
		} `json:"Config"`
	}
	if err := json.NewDecoder(body).Decode(&answer); err != nil {
		return ledger.Container{}, fmt.Errorf("docker: inspect container %s: read the answer: %w", id, err)
	}
	if !strings.HasPrefix(answer.ID, string(id)) {
		// Docker resolves a container's name before an ID prefix, so a
		// container named like the prefix answers for it.
		d.log.Warn("Docker answered for another container; it is not taken as this one's name",
			"container", string(id), "answered", answer.ID)
		return ledger.Container{}, notFound(id)
	}
	_, _ = io.Copy(io.Discard, body)
	return ledger.Container{
		ID:    id,
		Name:  strings.TrimPrefix(answer.Name, "/"),
		Image: answer.Config.Image,
	}, nil
}

// advice says what to do about a connection that failed, before its error.
func (d *Directory) advice(err error) string {
	switch {
	case errors.Is(err, fs.ErrPermission):
		return fmt.Sprintf("this account may not open the Docker socket %s: add it to the docker group, or start Ometsuke with -docker off: ", d.path)
	case errors.Is(err, fs.ErrNotExist):
		return fmt.Sprintf("no Docker socket at %s: ", d.path)
	}
	return ""
}

// message returns ": " and the message of Docker's error answer, at most
// 200 bytes of it, or nothing.
func message(body io.Reader) string {
	var answer struct {
		Message string `json:"message"`
	}
	if json.NewDecoder(io.LimitReader(body, 64<<10)).Decode(&answer) != nil || answer.Message == "" {
		return ""
	}
	m := answer.Message
	if len(m) > 200 {
		m = strings.ToValidUTF8(m[:200], "")
	}
	return ": " + m
}

func notFound(id ledger.ContainerID) error {
	return fmt.Errorf("container %q: %w", id, errs.ErrNotFound)
}

// isHexID reports whether id can be a Docker container ID or a prefix of
// one: lower-case hexadecimal, at most 64 characters. Anything else is
// never sent, so it cannot name a container or reach another path.
func isHexID(id ledger.ContainerID) bool {
	if id == "" || len(id) > maxIDLength {
		return false
	}
	for _, r := range string(id) {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}
