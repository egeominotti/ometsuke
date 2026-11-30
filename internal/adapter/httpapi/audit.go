package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app"
	"github.com/egeominotti/ometsuke/internal/app/audits"
)

// exportWriteWait bounds each write of the export: a client that stops
// reading for this long is cut off.
const exportWriteWait = 30 * time.Second

// ListAudit answers listAudit: the newest audits.MaxRows rows.
func (s *server) ListAudit(ctx context.Context, _ apitypes.ListAuditRequestObject) (apitypes.ListAuditResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids reading the global audit log"); err != nil {
		return nil, err
	}
	if s.audit == nil {
		return nil, notBuilt()
	}
	rows, err := s.audit.Rows(ctx, audits.MaxRows)
	if err != nil {
		return nil, err
	}
	return apitypes.ListAudit200JSONResponse(apitypes.FromAuditRows(rows)), nil
}

// ExportAudit answers exportAudit by streaming the log as it is read.
func (s *server) ExportAudit(ctx context.Context, _ apitypes.ExportAuditRequestObject) (apitypes.ExportAuditResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids exporting the global audit log"); err != nil {
		return nil, err
	}
	if s.audit == nil {
		return nil, notBuilt()
	}
	return exportResponse{ctx: ctx, audit: s.audit}, nil
}

// exportResponse writes the export straight to the response, rather than
// through the generated response's io.Reader, so that nothing is held and
// a failure part way can end the transfer as a failure.
type exportResponse struct {
	ctx   context.Context
	audit app.Audit
}

// VisitExportAuditResponse streams the export. The status is sent with the
// first line, or after the last for an empty log, so a failure before any
// line is an ordinary problem. A failure after one aborts the connection:
// the client sees a transfer that did not end, never a short file that
// looks whole.
func (e exportResponse) VisitExportAuditResponse(w http.ResponseWriter) error {
	h := w.Header()
	h.Set("Content-Type", "application/x-ndjson")
	h.Set("Content-Disposition", `attachment; filename="ometsuke-audit.jsonl"`)
	lw := &lazyWriter{w: w, rc: http.NewResponseController(w)}
	// The connection may serve another request after this one: it gets
	// no deadline of the export's.
	defer lw.rc.SetWriteDeadline(time.Time{}) //nolint:errcheck // as in Write
	if err := e.audit.Export(e.ctx, lw); err != nil {
		if !lw.started {
			h.Del("Content-Disposition")
			return err
		}
		panic(http.ErrAbortHandler)
	}
	if !lw.started {
		w.WriteHeader(http.StatusOK)
	}
	return nil
}

// lazyWriter sends the status on the first write of a byte, and gives each write
// exportWriteWait.
type lazyWriter struct {
	w       http.ResponseWriter
	rc      *http.ResponseController
	started bool
}

func (l *lazyWriter) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if !l.started {
		l.started = true
		l.w.WriteHeader(http.StatusOK)
	}
	// A writer without deadlines (a test's recorder) is written without one.
	_ = l.rc.SetWriteDeadline(time.Now().Add(exportWriteWait))
	return l.w.Write(p)
}
