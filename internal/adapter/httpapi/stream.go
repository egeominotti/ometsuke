package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
)

// pingInterval is how often the stream sends a comment, so clients and
// proxies see the connection alive. It is a variable so tests can shorten it.
var pingInterval = 15 * time.Second

// stream serves GET /api/v1/stream: each new entry as `event: entry` with the
// entry as one `data:` line of JSON, and `event: reset` when the viewer fell
// behind and the hub dropped it. It returns when the client disconnects or
// the subscription ends, and always closes the subscription.
func (s *server) stream(w http.ResponseWriter, r *http.Request) {
	sub := s.feed.Subscribe()
	defer sub.Close()

	rc := http.NewResponseController(w)
	// The stream has no end, so a server-wide write timeout must not cut it.
	// Writers that cannot clear the deadline have none to clear.
	_ = rc.SetWriteDeadline(time.Time{})
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	if err := rc.Flush(); err != nil {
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
			return // the client is gone
		}
	}
}

func send(w io.Writer, rc *http.ResponseController, msg string) error {
	if _, err := io.WriteString(w, msg); err != nil {
		return err
	}
	return rc.Flush()
}
