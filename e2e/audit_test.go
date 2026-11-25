package e2e

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type wireAuditRow struct {
	ID           int64     `json:"id"`
	At           time.Time `json:"at"`
	Verdict      string    `json:"verdict"`
	What         string    `json:"what"`
	Target       string    `json:"target"`
	Reason       string    `json:"reason"`
	By           string    `json:"by"`
	ReasonSource string    `json:"reason_source"`
}

type wireAuditRecord struct {
	ID           int64     `json:"id"`
	At           time.Time `json:"at"`
	ActorKind    string    `json:"actor_kind"`
	ActorName    string    `json:"actor_name"`
	Verdict      string    `json:"verdict"`
	Action       string    `json:"action"`
	Subject      string    `json:"subject"`
	Detail       string    `json:"detail"`
	Reason       string    `json:"reason"`
	ReasonSource string    `json:"reason_source"`
}

// TestTheConnectIsInTheAuditLog connects from the first run screen, as
// TestFirstRunConnects does, and reads the record of it in the log and in
// the export; a restart keeps it.
func TestTheConnectIsInTheAuditLog(t *testing.T) {
	fake := fakeTetragon(t)
	dir := filepath.Join(t.TempDir(), "data")
	addr := freeAddr(t)
	p := spawn(t, "-listen", addr, "-data", dir, "-operator", "Ada Lovelace")
	p.base = "http://" + addr
	p.waitReady()
	var log struct{ Rows []wireAuditRow }
	p.getJSON("/api/v1/audit", &log)
	if log.Rows == nil || len(log.Rows) != 0 {
		t.Fatalf("audit log at start = %+v, want []", log.Rows)
	}
	if status, title, detail := p.connect(fake.Addr()); status != http.StatusNoContent {
		t.Fatalf("connect = %d %q %q, want 204", status, title, detail)
	}
	p.count(53)

	p.getJSON("/api/v1/audit", &log)
	want := wireAuditRow{ID: 1, Verdict: "machine", What: "Connected to Tetragon", Target: fake.Addr(),
		Reason: "Asked for by Ada Lovelace", By: "Ometsuke", ReasonSource: "machine"}
	if len(log.Rows) != 1 {
		t.Fatalf("audit log = %+v, want one row", log.Rows)
	}
	got := log.Rows[0]
	if got.At.IsZero() || time.Since(got.At) > time.Minute {
		t.Errorf("the row's time %v is not the connect's", got.At)
	}
	got.At = time.Time{}
	if got != want {
		t.Errorf("row = %+v, want %+v", got, want)
	}

	resp, body := p.fetch(http.MethodGet, "/api/v1/audit/export", "")
	expect(t, "exportAudit", resp, http.StatusOK, map[string]string{
		"Content-Type":        "application/x-ndjson",
		"Content-Disposition": `attachment; filename="ometsuke-audit.jsonl"`,
		"Cache-Control":       "no-store",
	})
	lines := strings.Split(strings.TrimSuffix(body, "\n"), "\n")
	if len(lines) != 1 || !strings.HasSuffix(body, "\n") {
		t.Fatalf("export = %q, want one line", body)
	}
	dec := json.NewDecoder(strings.NewReader(lines[0]))
	dec.DisallowUnknownFields()
	var rec wireAuditRecord
	if err := dec.Decode(&rec); err != nil {
		t.Fatalf("the export's line %q: %v", lines[0], err)
	}
	if !rec.At.Equal(log.Rows[0].At) {
		t.Errorf("the export's time %v is not the row's %v", rec.At, log.Rows[0].At)
	}
	rec.At = time.Time{}
	wantRec := wireAuditRecord{ID: 1, ActorKind: "ometsuke", ActorName: "Ometsuke", Verdict: "machine", Action: "connect",
		Subject: fake.Addr(), Reason: "Asked for by Ada Lovelace", ReasonSource: "machine"}
	if rec != wantRec {
		t.Errorf("export = %+v, want %+v", rec, wantRec)
	}

	if err := p.stop(5 * time.Second); err != nil {
		t.Fatalf("stop: %v", err)
	}
	next := startWithout(t, dir)
	next.waitAgent("connected")
	next.getJSON("/api/v1/audit", &log)
	// Connecting at start to the kept socket is not a new request.
	if len(log.Rows) != 1 || log.Rows[0].ID != 1 {
		t.Errorf("after a restart the audit log = %+v, want the one record", log.Rows)
	}
}
