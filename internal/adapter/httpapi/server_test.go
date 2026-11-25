package httpapi_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/apptest"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

var base = time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)

func serve(t *testing.T, v *apptest.Viewer, log *slog.Logger) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(httpapi.New(httpapi.Deps{Viewer: v, Feed: &apptest.Feed{Sub: apptest.NewSubscription()}, Log: log, Token: testToken}))
	t.Cleanup(srv.Close)
	return srv
}

// get fetches path and returns the response with its body read.
func get(t *testing.T, srv *httptest.Server, path string) (*http.Response, []byte) {
	t.Helper()
	resp, err := srv.Client().Get(srv.URL + path)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return resp, body
}

// decode checks the status and content type, then decodes the body into v.
func decode(t *testing.T, resp *http.Response, body []byte, status int, contentType string, v any) {
	t.Helper()
	if resp.StatusCode != status {
		t.Fatalf("status = %d, want %d; body %s", resp.StatusCode, status, body)
	}
	if got := resp.Header.Get("Content-Type"); got != contentType {
		t.Fatalf("content type = %q, want %q", got, contentType)
	}
	if err := json.Unmarshal(body, v); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}
}

// problem checks for a problem document with the given status and title.
func problem(t *testing.T, resp *http.Response, body []byte, status int, title string) apitypes.Problem {
	t.Helper()
	var p apitypes.Problem
	decode(t, resp, body, status, "application/problem+json", &p)
	if p.Status != status || p.Title != title {
		t.Fatalf("problem = %+v, want status %d and title %q", p, status, title)
	}
	return p
}

func entry(t *testing.T, exec ledger.ExecID, kind ledger.Kind, at time.Time) ledger.Entry {
	t.Helper()
	return porttest.MakeEntry(t, porttest.Spec{Kind: kind, Exec: exec, Binary: "/bin/sh", At: at})
}

func TestListEntries(t *testing.T) {
	a := entry(t, "exec-2", ledger.KindKprobe, base.Add(time.Second))
	b := entry(t, "exec-1", ledger.KindExec, base)
	next := b.Cursor()
	v := &apptest.Viewer{Page: ledger.Page{Entries: []ledger.Entry{a, b}, Next: &next}}
	srv := serve(t, v, nil)

	resp, body := get(t, srv, "/api/v1/entries?limit=2&kind=exec&kind=kprobe&min_severity=high")
	var page apitypes.EntryPage
	decode(t, resp, body, http.StatusOK, "application/json", &page)
	if len(page.Entries) != 2 || page.Entries[0].ID != string(a.ID) || page.Entries[1].ID != string(b.ID) {
		t.Fatalf("entries = %+v, want %s then %s", page.Entries, a.ID, b.ID)
	}
	if page.Next == nil {
		t.Fatal("next is null, want the page's cursor")
	}
	got, err := apitypes.DecodeCursor(*page.Next)
	if err != nil || !got.At.Equal(next.At) || got.ID != next.ID {
		t.Fatalf("next decodes to %+v (%v), want %+v", got, err, next)
	}

	q := v.LastQuery()
	if !slices.Equal(q.Kinds, []ledger.Kind{ledger.KindExec, ledger.KindKprobe}) ||
		q.MinSeverity != ledger.SeverityHigh || q.Limit != 2 || q.Before != nil {
		t.Fatalf("viewer got %+v", q)
	}
}

func TestListEntriesBeforeCursor(t *testing.T) {
	v := &apptest.Viewer{}
	srv := serve(t, v, nil)
	c := ledger.Cursor{At: base.Add(1234), ID: "0123456789abcdef"}

	resp, body := get(t, srv, "/api/v1/entries?before="+url.QueryEscape(apitypes.EncodeCursor(c)))
	var raw map[string]json.RawMessage
	decode(t, resp, body, http.StatusOK, "application/json", &raw)
	if string(raw["entries"]) != "[]" || string(raw["next"]) != "null" {
		t.Fatalf("last page = %s, want entries [] and next null", body)
	}
	q := v.LastQuery()
	if q.Before == nil || !q.Before.At.Equal(c.At) || q.Before.ID != c.ID {
		t.Fatalf("viewer got before %+v, want %+v", q.Before, c)
	}
}

func TestBadCursorIs400(t *testing.T) {
	srv := serve(t, &apptest.Viewer{}, nil)
	resp, body := get(t, srv, "/api/v1/entries?before=!!!")
	problem(t, resp, body, http.StatusBadRequest, "Invalid request")
}

func TestInvalidQueryIs400(t *testing.T) {
	v := &apptest.Viewer{}
	srv := serve(t, v, nil)
	// Each query also sets a valid policy, so a call that reached the viewer
	// would leave a non-zero query even where the bad value itself is zero.
	for _, query := range []string{
		"kind=bogus",
		"kind=exec&kind=",
		"min_severity=extreme",
		"limit=0",
		"limit=501",
		"limit=ten",
	} {
		t.Run(query, func(t *testing.T) {
			resp, body := get(t, srv, "/api/v1/entries?policy=marker&"+query)
			if p := problem(t, resp, body, http.StatusBadRequest, "Invalid request"); p.Detail == nil {
				t.Fatal("problem has no detail")
			}
			if q := v.LastQuery(); !reflect.DeepEqual(q, ledger.Query{}) {
				t.Fatalf("the viewer was called with %+v", q)
			}
		})
	}
}

func TestGetEntry(t *testing.T) {
	e := entry(t, "exec-1", ledger.KindExec, base)
	v := &apptest.Viewer{Detail: ledger.Detail{
		Entry:     e,
		Process:   ledger.Process{ProcessRef: e.Process},
		Container: ledger.Container{ID: "c1", Name: "web", Image: "nginx:1"},
	}}
	srv := serve(t, v, nil)

	resp, body := get(t, srv, "/api/v1/entries/"+string(e.ID))
	var d apitypes.EntryDetail
	decode(t, resp, body, http.StatusOK, "application/json", &d)
	if d.Entry.ID != string(e.ID) || d.Process.ExecID != "exec-1" || d.Container.Image != "nginx:1" {
		t.Fatalf("detail = %+v", d)
	}
	if !bytes.Contains(body, []byte(`"lineage":[]`)) {
		t.Fatalf("lineage is not [] in %s", body)
	}
}

func TestEntryNotFoundIs404(t *testing.T) {
	err := fmt.Errorf("entry %q: %w", "nope", errs.ErrNotFound)
	srv := serve(t, &apptest.Viewer{Err: err}, nil)
	resp, body := get(t, srv, "/api/v1/entries/nope")
	p := problem(t, resp, body, http.StatusNotFound, "Not found")
	if p.Detail == nil || *p.Detail != err.Error() {
		t.Fatalf("detail = %v, want %q", p.Detail, err.Error())
	}
}

func TestUnexpectedErrorIs500WithoutDetail(t *testing.T) {
	var logs bytes.Buffer
	log := slog.New(slog.NewTextHandler(&logs, nil))
	srv := serve(t, &apptest.Viewer{Err: errors.New("disk on fire")}, log)

	for _, path := range []string{"/api/v1/entries", "/api/v1/entries/x", "/api/v1/containers/c1/tree"} {
		resp, body := get(t, srv, path)
		if strings.Contains(string(body), "disk on fire") {
			t.Fatalf("%s leaked the error: %s", path, body)
		}
		if p := problem(t, resp, body, http.StatusInternalServerError, "Unavailable"); p.Detail != nil {
			t.Fatalf("%s: detail = %q, want none", path, *p.Detail)
		}
	}
	if !strings.Contains(logs.String(), "disk on fire") {
		t.Fatalf("the error was not logged: %q", logs.String())
	}
}

func TestContainerTree(t *testing.T) {
	proc := func(exec ledger.ExecID) ledger.Process {
		return ledger.Process{ExecID: exec, Container: "c1", Started: base}
	}
	v := &apptest.Viewer{Forest: ledger.Tree{Roots: []ledger.TreeNode{
		{Process: proc("init"), Children: []ledger.TreeNode{{Process: proc("child")}}},
	}, Truncated: true}}
	srv := serve(t, v, nil)

	resp, body := get(t, srv, "/api/v1/containers/c1/tree")
	var tree apitypes.ProcessTree
	decode(t, resp, body, http.StatusOK, "application/json", &tree)
	if len(tree.Roots) != 1 || tree.Roots[0].Process.ExecID != "init" ||
		len(tree.Roots[0].Children) != 1 || tree.Roots[0].Children[0].Process.ExecID != "child" {
		t.Fatalf("tree = %+v", tree)
	}
	if !bytes.Contains(body, []byte(`"children":[]`)) {
		t.Fatalf("leaf children are not [] in %s", body)
	}
	if !tree.Truncated {
		t.Fatalf("truncated is not true in %s", body)
	}

	invalid := &apptest.Viewer{Err: fmt.Errorf("container id is empty: %w", errs.ErrInvalid)}
	resp, body = get(t, serve(t, invalid, nil), "/api/v1/containers/c1/tree")
	problem(t, resp, body, http.StatusBadRequest, "Invalid request")
}
