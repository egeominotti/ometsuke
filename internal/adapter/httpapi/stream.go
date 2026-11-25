package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
)

// pingInterval is how often the stream sends a comment, so clients and
// proxies see the connection alive. It is a variable so tests can shorten it.
var pingInterval = 15 * time.Second

// writeGrace is how long one write to the stream may take, counted in ping
// intervals. Each send moves the write deadline this far ahead, which replaces
// any server-wide write timeout: the stream lives as long as the client
// reads, and a client that stops reading is cut off.
const writeGrace = 3

// stream serves GET /api/v1/stream: each new entry as `event: entry` with the
// entry as one `data:` line of JSON, and `event: reset` when the viewer fell
// behind and the hub dropped it. It returns when the client disconnects or
// stops reading, the subscription ends, or the server shuts down, and always
// closes the subscription.
// Any other method, HEAD included, is answered 405 without subscribing.
func (s *server) stream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	sub := s.feed.Subscribe()
	defer sub.Close()

	rc := http.NewResponseController(w)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	// A comment as the first bytes: a proxy that holds the headers until the
	// body starts passes the stream through at once, not at the first ping.
	if err := send(w, rc, ": open\n\n"); err != nil {
		s.log.ErrorContext(r.Context(), "stream cannot flush", "err", err)
		return
	}

	ping := time.NewTicker(pingInterval)
	defer ping.Stop()
	for {
		var msg string
		select {
		case <-r.Context().Done():
			return
		case <-s.shutdown:
			return
		case <-ping.C:
			msg = ": ping\n\n"
		case e, ok := <-sub.C():
			if !ok {
				if sub.Dropped() {
					_ = send(w, rc, "event: reset\ndata: {}\n\n")
				}
				return
			}
			// JSON escapes control characters, so the entry fits one line.
			data, err := json.Marshal(apitypes.FromEntry(e))
			if err != nil {
				s.log.ErrorContext(r.Context(), "stream cannot encode entry", "id", e.ID, "err", err)
				continue
			}
			msg = "event: entry\ndata: " + string(data) + "\n\n"
		}
		if err := send(w, rc, msg); err != nil {
			return // the client is gone or stopped reading
		}
	}
}

// send writes msg and flushes it under a fresh write deadline. A writer that
// cannot set deadlines has none to move, so that error is ignored.
func send(w io.Writer, rc *http.ResponseController, msg string) error {
	err := rc.SetWriteDeadline(time.Now().Add(writeGrace * pingInterval))
	if err != nil && !errors.Is(err, http.ErrNotSupported) {
		return err
	}
	if _, err := io.WriteString(w, msg); err != nil {
		return err
	}
	return rc.Flush()
}
