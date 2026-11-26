package httpapi_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	"github.com/egeominotti/ometsuke/internal/app/apptest"
	"github.com/egeominotti/ometsuke/internal/app/audits"
)

// auditServer serves the API with a as its audit log.
func auditServer(a *apptest.Audit) http.Handler {
	return httpapi.New(httpapi.Deps{Viewer: &apptest.Viewer{}, Feed: &apptest.Feed{Sub: apptest.NewSubscription()},
		Audit: a, Log: discardLog(), Token: testToken})
}

func TestListAuditMapsEachField(t *testing.T) {
	a := &apptest.Audit{List: []audits.Row{{
		ID: 7, At: time.Date(2026, 11, 25, 15, 2, 11, 0, time.FixedZone("CET", 3600)), Verdict: "rejected",
		What: "Rejected: Kill pid 44817", Target: "pid 44817, /usr/bin/rsync", Reason: "Known backup job.",
		By: "ada, editing Ometsuke's draft", Source: "draft-edited",
	}}}
	code, body := getBody(t, auditServer(a), "/api/v1/audit")
	want := `{"rows":[{"at":"2026-11-25T14:02:11Z","by":"ada, editing Ometsuke's draft","id":7,"reason":"Known backup job.",` +
		`"reason_source":"draft-edited","target":"pid 44817, /usr/bin/rsync","verdict":"rejected","what":"Rejected: Kill pid 44817"}]}`
	if code != http.StatusOK || body != want {
		t.Errorf("listAudit = %d\n%s\nwant\n%s", code, body, want)
	}
	if a.Asked != audits.MaxRows {
		t.Errorf("listAudit asked for %d rows, want %d", a.Asked, audits.MaxRows)
	}
}

func TestAnEmptyAuditLog(t *testing.T) {
	h := auditServer(&apptest.Audit{})
	if code, body := getBody(t, h, "/api/v1/audit"); code != http.StatusOK || body != `{"rows":[]}` {
		t.Errorf("listAudit = %d %s", code, body)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, loopbackGet("/api/v1/audit/export"))
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 || rec.Header().Get("Content-Type") != "application/x-ndjson" {
		t.Errorf("exportAudit of an empty log = %d %q %q", rec.Code, rec.Header().Get("Content-Type"), rec.Body.String())
	}
}

func TestExportAuditIsAnAttachmentOfJSONLines(t *testing.T) {
	lines := `{"id":1,"action":"connect"}` + "\n" + `{"id":2,"action":"policy-load"}` + "\n"
	rec := httptest.NewRecorder()
	auditServer(&apptest.Audit{Lines: lines}).ServeHTTP(rec, loopbackGet("/api/v1/audit/export"))
	if rec.Code != http.StatusOK || rec.Body.String() != lines {
		t.Fatalf("exportAudit = %d %q", rec.Code, rec.Body.String())
	}
	for k, v := range map[string]string{
		"Content-Type":        "application/x-ndjson",
		"Content-Disposition": `attachment; filename="ometsuke-audit.jsonl"`,
		"Cache-Control":       "no-store",
	} {
		if got := rec.Header().Get(k); got != v {
			t.Errorf("%s = %q, want %q", k, got, v)
		}
	}
	for i, l := range strings.Split(strings.TrimSuffix(rec.Body.String(), "\n"), "\n") {
		var v map[string]any
		if err := json.Unmarshal([]byte(l), &v); err != nil {
			t.Errorf("line %d is not JSON: %v", i+1, err)
		}
	}
}

func TestAnExportThatFailsBeforeALineIsAProblem(t *testing.T) {
	rec := httptest.NewRecorder()
	auditServer(&apptest.Audit{ExportErr: errors.New("disk I/O error")}).ServeHTTP(rec, loopbackGet("/api/v1/audit/export"))
	p := problemOf(t, rec)
	if rec.Code != http.StatusInternalServerError || p.Detail != nil || rec.Header().Get("Content-Disposition") != "" {
		t.Errorf("exportAudit = %d %+v, disposition %q", rec.Code, p, rec.Header().Get("Content-Disposition"))
	}
	if code, _ := getBody(t, auditServer(&apptest.Audit{Err: errors.New("disk I/O error")}), "/api/v1/audit"); code != http.StatusInternalServerError {
		t.Errorf("listAudit of a failing log = %d", code)
	}
}

// TestAnExportThatFailsPartWayIsCutOff: the client must not take the lines
// it got for the whole log.
func TestAnExportThatFailsPartWayIsCutOff(t *testing.T) {
	// Enough lines to reach the network before the simulated read error.
	lines := strings.Repeat(`{"id":1}`+"\n", 4096)
	srv := httptest.NewServer(auditServer(&apptest.Audit{Lines: lines, ExportErr: errors.New("disk I/O error")}))
	defer srv.Close()
	srv.Config.ErrorLog = nil
	req, err := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/audit/export", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = "127.0.0.1:7070"
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatalf("the first lines did not reach the client: %v", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if len(body) == 0 || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("read %d bytes, %v; want a partial transfer followed by unexpected EOF", len(body), err)
	}
}

func TestTheAuditLogWithoutItsAreaIsNotBuilt(t *testing.T) {
	h := httpapi.New(httpapi.Deps{Viewer: &apptest.Viewer{}, Feed: &apptest.Feed{Sub: apptest.NewSubscription()}, Log: discardLog()})
	for _, path := range []string{"/api/v1/audit", "/api/v1/audit/export"} {
		if code, _ := getBody(t, h, path); code != http.StatusServiceUnavailable {
			t.Errorf("%s without an audit log = %d, want 503", path, code)
		}
	}
}
