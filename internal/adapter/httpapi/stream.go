package httpapi

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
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

// wireJSON are the json/v2 options under which an entry reads byte for byte
// as encoding/json's v1 API writes it, and as the API's other responses
// write it: text that is not UTF-8 becomes U+FFFD instead of an error, <, >
// and & and the JavaScript line separators are escaped, and a nil slice or
// map is null.
var wireJSON = json.JoinOptions(
	jsontext.AllowInvalidUTF8(true),
	jsontext.EscapeForHTML(true),
	jsontext.EscapeForJS(true),
	json.FormatNilSliceAsNull(true),
	json.FormatNilMapAsNull(true),
)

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
	if err := send(w, rc, []byte(": open\n\n")); err != nil {
		s.log.ErrorContext(r.Context(), "stream cannot flush", "err", err)
		return
	}

	ping := time.NewTicker(pingInterval)
	defer ping.Stop()
	// One buffer for the stream's events: an entry is framed and encoded in
	// it, without a copy per entry.
	var buf bytes.Buffer
	for {
		var msg []byte
		select {
		case <-r.Context().Done():
			return
		case <-s.shutdown:
			return
		case <-ping.C:
			msg = []byte(": ping\n\n")
		case e, ok := <-sub.C():
			if !ok {
				if sub.Dropped() {
					_ = send(w, rc, []byte("event: reset\ndata: {}\n\n"))
				}
				return
			}
			buf.Reset()
			buf.WriteString("event: entry\ndata: ")
			// JSON escapes control characters, so the entry fits one line.
			if err := json.MarshalWrite(&buf, apitypes.FromEntry(e), wireJSON); err != nil {
				s.log.ErrorContext(r.Context(), "stream cannot encode entry", "id", e.ID, "err", err)
				continue
			}
			buf.WriteString("\n\n")
			msg = buf.Bytes()
		}
		if err := send(w, rc, msg); err != nil {
			return // the client is gone or stopped reading
		}
	}
}

// send writes msg and flushes it under a fresh write deadline. A writer that
// cannot set deadlines has none to move, so that error is ignored.
func send(w http.ResponseWriter, rc *http.ResponseController, msg []byte) error {
	err := rc.SetWriteDeadline(time.Now().Add(writeGrace * pingInterval))
	if err != nil && !errors.Is(err, http.ErrNotSupported) {
		return err
	}
	if _, err := w.Write(msg); err != nil {
		return err
	}
	return rc.Flush()
}
