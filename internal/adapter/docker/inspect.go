package docker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

const (
	// maxAnswer bounds the inspect answer read; a longer one is a failure.
	maxAnswer = 4 << 20
	// maxText bounds a name or an image kept, in bytes, cutMark included.
	maxText = 256
	// cutMark ends a name or an image that was cut.
	cutMark = "…"
	// maxIDLength is the length of a full Docker container ID.
	maxIDLength = 64
)

// outcome is what one request to Docker gave.
type outcome struct {
	c   ledger.Container
	err error
	// unreachable is set when Docker could not be reached or did not answer
	// in time, which fails every lookup, not only this one.
	unreachable bool
	// answered is the ID of another container Docker answered for, when
	// err is a miss for that reason.
	answered string
}

// inspect asks Docker for the container id names.
func (d *Directory) inspect(ctx context.Context, id ledger.ContainerID) outcome {
	ctx, cancel := context.WithTimeout(ctx, d.timeout)
	defer cancel()
	fail := func(format string, args ...any) outcome {
		return outcome{err: fmt.Errorf("docker: inspect container %s: "+format, append([]any{id}, args...)...)}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://docker/containers/"+string(id)+"/json", nil)
	if err != nil {
		return fail("%w", err)
	}
	resp, err := d.client.Do(req)
	if err != nil {
		out := fail("%s%w", d.advice(err), err)
		out.unreachable = true
		return out
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxAnswer))
		return outcome{err: notFound(id)}
	default:
		return fail("%s%s", resp.Status, message(resp.Body))
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxAnswer+1))
	switch {
	case err != nil:
		// Docker answered with headers, so it is reachable: a body that runs
		// out of time is this container's failure (a huge inspect answer),
		// kept for this ID only, never one that puts Docker down for all.
		return fail("read the answer: %w", err)
	case len(body) > maxAnswer:
		return fail("answer too large: more than %d bytes", maxAnswer)
	}
	var answer struct {
		ID     string `json:"Id"`
		Name   string `json:"Name"`
		Config struct {
			Image string `json:"Image"`
		} `json:"Config"`
	}
	if err := json.Unmarshal(body, &answer); err != nil {
		return fail("read the answer: %w", err)
	}
	if !strings.HasPrefix(answer.ID, string(id)) {
		return outcome{err: notFound(id), answered: cut(answer.ID)}
	}
	return outcome{c: ledger.Container{
		ID:    id,
		Name:  cut(strings.TrimPrefix(answer.Name, "/")),
		Image: cut(answer.Config.Image),
	}}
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

// cut returns s when it fits in maxText bytes; otherwise its start, cut at a
// character boundary, and cutMark, together at most maxText bytes. Docker
// allows longer names and image references than any screen shows, and a
// cut one still says what it is, where an empty one would not.
func cut(s string) string {
	if len(s) <= maxText {
		return s
	}
	end := maxText - len(cutMark)
	for end > 0 && !utf8.RuneStart(s[end]) {
		end--
	}
	return s[:end] + cutMark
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
