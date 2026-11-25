package audits_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/audits"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

var base = time.Date(2026, 11, 25, 14, 2, 11, 0, time.UTC)

// filled is a store holding n connect records, a second apart.
func filled(t *testing.T, n int) port.UnitOfWork {
	t.Helper()
	store := porttest.NewStore()
	ctx := context.Background()
	err := store.Do(ctx, func(r port.Repos) error {
		for i := range n {
			rec := audit.ByOmetsuke(base.Add(time.Duration(i)*time.Second), audit.ActConnect, "unix:///s", "", "Asked for by ada")
			if _, err := r.Audit().Append(ctx, rec); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func TestRowsAreNewestFirstInWords(t *testing.T) {
	rows, err := audits.New(filled(t, 3)).Rows(context.Background(), audits.MaxRows)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[0].ID != 3 || rows[2].ID != 1 {
		t.Fatalf("rows = %+v", rows)
	}
	want := audits.Row{ID: 3, At: base.Add(2 * time.Second), Verdict: "machine", What: "Connected to Tetragon",
		Target: "unix:///s", Reason: "Asked for by ada", By: "Ometsuke", Source: "machine"}
	if rows[0] != want {
		t.Errorf("row = %+v, want %+v", rows[0], want)
	}
}

func TestRowsOfAnEmptyLog(t *testing.T) {
	rows, err := audits.New(porttest.NewStore()).Rows(context.Background(), 1)
	if err != nil || rows == nil || len(rows) != 0 {
		t.Errorf("rows = %#v, %v; want an empty list", rows, err)
	}
}

func TestRowsLimit(t *testing.T) {
	s := audits.New(filled(t, 3))
	if rows, err := s.Rows(context.Background(), 2); err != nil || len(rows) != 2 {
		t.Errorf("Rows(2) = %d rows, %v", len(rows), err)
	}
	for _, limit := range []int{0, -1, audits.MaxRows + 1} {
		if _, err := s.Rows(context.Background(), limit); !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("Rows(%d) = %v, want errs.ErrInvalid", limit, err)
		}
	}
}

func TestExportIsOneJSONObjectPerLineOldestFirst(t *testing.T) {
	store := filled(t, 2)
	ctx := context.Background()
	s, err := audit.NewSeal(audit.Operator("Ada Lovelace"), base.Add(time.Hour), audit.Rejected, "Known <backup> job.", "Known <backup> job.")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Do(ctx, func(r port.Repos) error {
		_, err := r.Audit().Append(ctx, audit.Sealed(s, audit.ActCaseSeal, "pid 1\n", "Kill pid 1"))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := audits.New(store).Export(ctx, &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("export = %q, want 3 lines", out.String())
	}
	var last map[string]any
	dec := json.NewDecoder(strings.NewReader(lines[2]))
	dec.UseNumber()
	if err := dec.Decode(&last); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"id": json.Number("3"), "at": "2026-11-25T15:02:11Z", "actor_kind": "operator", "actor_name": "Ada Lovelace",
		"verdict": "rejected", "action": "case-seal", "subject": "pid 1\n", "detail": "Kill pid 1",
		"reason": "Known <backup> job.", "reason_source": "draft-accepted",
	}
	if len(last) != len(want) {
		t.Errorf("keys = %v, want %v", last, want)
	}
	for k, v := range want {
		if last[k] != v {
			t.Errorf("%s = %#v, want %#v", k, last[k], v)
		}
	}
	if !strings.Contains(lines[0], `"id":1,`) || !strings.Contains(lines[1], `"id":2,`) {
		t.Errorf("not oldest first: %q", lines[:2])
	}
}

func TestExportOfAnEmptyLogIsEmpty(t *testing.T) {
	var out bytes.Buffer
	if err := audits.New(porttest.NewStore()).Export(context.Background(), &out); err != nil || out.Len() != 0 {
		t.Errorf("export = %q, %v; want nothing", out.String(), err)
	}
}

// failingWriter fails every write.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("the client went away") }

func TestExportReportsAWriteThatFails(t *testing.T) {
	// More than the buffer holds, so the failure meets the encoder too.
	if err := audits.New(filled(t, 200)).Export(context.Background(), failingWriter{}); err == nil {
		t.Error("an export to a failing writer succeeded")
	}
	if err := audits.New(filled(t, 1)).Export(context.Background(), failingWriter{}); err == nil {
		t.Error("an export whose flush failed succeeded")
	}
}
