package httpapi

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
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
	nodeFilter := strings.TrimSpace(r.URL.Query().Get("node"))
	if nodeFilter != "" {
		if err := domainfleet.ValidateNodeID(domainfleet.NodeID(nodeFilter)); err != nil {
			writeEnterpriseErr(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := s.checkNodeAccess(r.Context(), domainfleet.NodeID(nodeFilter)); err != nil {
			s.writeClusterScopeErr(w, err)
			return
		}
	}
	if s.feed == nil {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, "live event stream is unavailable")
		return
	}
	allowedNodes, scoped := s.allowedNodeSet(r.Context())
	sub := s.feed.Subscribe()
	defer sub.Close()

	rc := http.NewResponseController(w)
	sw := streamWriter{w: w, rc: rc, canDeadline: true}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	// A comment as the first bytes: a proxy that holds the headers until the
	// body starts passes the stream through at once, not at the first ping.
	if err := sw.send([]byte(": open\n\n")); err != nil {
		s.log.ErrorContext(r.Context(), "stream cannot flush", "err", err)
		return
	}

	ping := time.NewTicker(pingInterval)
	defer ping.Stop()
	// One buffer for the stream's events: an entry is framed and encoded in
	// it, without a copy per entry.
	var buf bytes.Buffer
	var wire apitypes.Entry
	for {
		var msg []byte
		select {
		case <-r.Context().Done():
			return
		case <-s.shutdown:
			return
		case <-ping.C:
			if scoped {
				allowedNodes, scoped = s.allowedNodeSet(r.Context())
			}
			msg = []byte(": ping\n\n")
		case e, ok := <-sub.C():
			if !ok {
				if sub.Dropped() {
					_ = sw.send([]byte("event: reset\ndata: {}\n\n"))
				}
				return
			}
			if nodeFilter != "" && e.Node != nodeFilter {
				continue
			}
			if scoped && !allowedNodes[strings.TrimSpace(e.Node)] {
				continue
			}
			buf.Reset()
			buf.WriteString("event: entry\ndata: ")
			// JSON escapes control characters, so the entry fits one line.
			wire = apitypes.FromEntry(e)
			if err := json.MarshalWrite(&buf, &wire, wireJSON); err != nil {
				s.log.ErrorContext(r.Context(), "stream cannot encode entry", "id", e.ID, "err", err)
				continue
			}
			buf.WriteString("\n\n")
			msg = buf.Bytes()
		}
		if err := sw.send(msg); err != nil {
			return // the client is gone or stopped reading
		}
	}
}

type streamWriter struct {
	w           http.ResponseWriter
	rc          *http.ResponseController
	canDeadline bool
	deadlineSet time.Time
}

// send writes msg and flushes it under a fresh write deadline. A writer that
// cannot set deadlines has none to move, so that error is ignored and future
// sends skip the call.
func (s *streamWriter) send(msg []byte) error {
	if s.canDeadline {
		grace := writeGrace * pingInterval
		now := time.Now()
		if s.deadlineSet.IsZero() || now.Sub(s.deadlineSet) >= grace/4 {
			err := s.rc.SetWriteDeadline(now.Add(grace))
			if errors.Is(err, http.ErrNotSupported) {
				s.canDeadline = false
			} else if err != nil {
				return err
			} else {
				s.deadlineSet = now
			}
		}
	}
	if _, err := s.w.Write(msg); err != nil {
		return err
	}
	return s.rc.Flush()
}
