package porttest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// auditCases are the contract's cases for the AuditLog.
var auditCases = []struct {
	name string
	run  func(*testing.T, port.UnitOfWork)
}{
	{"AuditNewestFirstWithRisingIDs", auditNewestFirst},
	{"AuditAllOldestFirst", auditAllOldestFirst},
	{"AuditExportRange", auditExportRange},
	{"AuditTimeAtUnixEpoch", auditTimeAtUnixEpoch},
	{"AuditAllStopsWhenAsked", auditAllStops},
	{"AuditNewestRefusesNonPositiveLimit", auditNewestRefusesLimit},
	{"AuditRollsBack", auditRollsBack},
	{"AuditAppendInsideReadFails", auditAppendInsideReadFails},
	{"AuditRefusesAnIncompleteRecord", auditRefusesIncomplete},
}

var auditBase = time.Date(2026, 11, 25, 14, 2, 11, 123456789, time.UTC)

func auditExportRange(t *testing.T, u port.UnitOfWork) {
	ctx := t.Context()
	added := appendAll(t, u, auditRecords(t))
	var through int64
	if err := u.Read(ctx, func(r port.Repos) (err error) {
		through, err = r.Audit().LastID(ctx)
		return err
	}); err != nil || through != added[2].ID {
		t.Fatalf("last audit ID = %d, err=%v", through, err)
	}
	appendAll(t, u, auditRecords(t))
	err := u.Read(ctx, func(r port.Repos) error {
		log := r.Audit()
		first, err := log.ExportPage(ctx, through, nil, 2)
		if err != nil {
			return err
		}
		if len(first) != 2 || first[0].ID != added[0].ID || first[1].ID != added[1].ID {
			t.Fatalf("first export page = %+v", first)
		}
		last, err := log.ExportPage(ctx, through, &first[1], 2)
		if err != nil {
			return err
		}
		if len(last) != 1 || last[0].ID != added[2].ID {
			t.Errorf("second export page = %+v", last)
		}
		if _, err := log.ExportPage(ctx, through, nil, 0); !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("zero export limit = %v", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// auditRecords are a seal and two acts of Ometsuke, the second at the same
// time as the seal, so that ID orders them.
func auditRecords(t *testing.T) []audit.Record {
	t.Helper()
	s, err := audit.NewSeal(audit.Operator("Ada Lovelace"), auditBase, audit.Approved, "Seven clean days.", "Seven clean days.")
	if err != nil {
		t.Fatal(err)
	}
	return []audit.Record{
		audit.ByOmetsuke(auditBase.Add(-time.Hour), audit.ActConnect, "unix:///var/run/tetragon/tetragon.sock", "", "Asked for by Ada Lovelace"),
		audit.Sealed(s, audit.ActPolicyEnforce, "tmp-binary-connect", ""),
		audit.ByOmetsuke(auditBase, audit.ActPolicyReload, "a\x1b[31m\nb", "5", "Kept copies were reloaded in watch mode"),
	}
}

// appendAll appends rs in one Do and returns them with their IDs.
func appendAll(t *testing.T, u port.UnitOfWork, rs []audit.Record) []audit.Record {
	t.Helper()
	out := make([]audit.Record, len(rs))
	do(t, u, func(ctx context.Context, r port.Repos) error {
		for i, rec := range rs {
			got, err := r.Audit().Append(ctx, rec)
			if err != nil {
				return err
			}
			out[i] = got
		}
		return nil
	})
	return out
}

func newest(t *testing.T, u port.UnitOfWork, limit int) []audit.Record {
	t.Helper()
	ctx := context.Background()
	var rs []audit.Record
	if err := u.Read(ctx, func(r port.Repos) (err error) {
		rs, err = r.Audit().Newest(ctx, limit)
		return err
	}); err != nil {
		t.Fatalf("Newest: %v", err)
	}
	return rs
}

func sameRecord(t *testing.T, what string, got, want audit.Record) {
	t.Helper()
	if !got.At.Equal(want.At) {
		t.Errorf("%s: at %v, want %v", what, got.At, want.At)
	}
	got.At, want.At = time.Time{}, time.Time{}
	if got != want {
		t.Errorf("%s = %+v, want %+v", what, got, want)
	}
}

func auditNewestFirst(t *testing.T, u port.UnitOfWork) {
	added := appendAll(t, u, auditRecords(t))
	for i := 1; i < len(added); i++ {
		if added[i].ID <= added[i-1].ID {
			t.Fatalf("IDs do not rise: %d then %d", added[i-1].ID, added[i].ID)
		}
	}
	more := appendAll(t, u, auditRecords(t)[:1])
	if more[0].ID <= added[2].ID {
		t.Errorf("the next Do's ID %d is not above %d", more[0].ID, added[2].ID)
	}
	got := newest(t, u, 10)
	want := []audit.Record{added[2], added[1], more[0], added[0]}
	if len(got) != len(want) {
		t.Fatalf("Newest = %d records, want %d", len(got), len(want))
	}
	for i := range want {
		sameRecord(t, "newest", got[i], want[i])
	}
	if got := newest(t, u, 2); len(got) != 2 || got[0].ID != added[2].ID || got[1].ID != added[1].ID {
		t.Errorf("Newest(2) = %+v", got)
	}
}

func auditTimeAtUnixEpoch(t *testing.T, u port.UnitOfWork) {
	r := audit.ByOmetsuke(time.Unix(0, 0).UTC(), audit.ActConnect, "unix:///s", "", "Asked for by ada")
	want := appendAll(t, u, []audit.Record{r})[0]
	got := newest(t, u, 1)
	if len(got) != 1 {
		t.Fatalf("Newest = %+v, want the record at the Unix epoch", got)
	}
	sameRecord(t, "Unix epoch", got[0], want)
}

func auditAllOldestFirst(t *testing.T, u port.UnitOfWork) {
	if got := collectAll(t, u, 0); len(got) != 0 {
		t.Errorf("All of an empty log = %+v", got)
	}
	added := appendAll(t, u, auditRecords(t))
	got := collectAll(t, u, 0)
	if len(got) != len(added) {
		t.Fatalf("All = %d records, want %d", len(got), len(added))
	}
	for i := range added {
		sameRecord(t, "all", got[i], added[i])
	}
}

func auditAllStops(t *testing.T, u port.UnitOfWork) {
	appendAll(t, u, auditRecords(t))
	if got := collectAll(t, u, 1); len(got) != 1 {
		t.Errorf("All stopped after one yielded %d", len(got))
	}
}

// collectAll reads All in a Read, stopping after stop records when stop is
// above 0.
func collectAll(t *testing.T, u port.UnitOfWork, stop int) []audit.Record {
	t.Helper()
	ctx := context.Background()
	var out []audit.Record
	if err := u.Read(ctx, func(r port.Repos) error {
		for rec, err := range r.Audit().All(ctx) {
			if err != nil {
				return err
			}
			out = append(out, rec)
			if stop > 0 && len(out) == stop {
				break
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("All: %v", err)
	}
	return out
}

func auditNewestRefusesLimit(t *testing.T, u port.UnitOfWork) {
	ctx := context.Background()
	for _, limit := range []int{0, -1} {
		err := u.Read(ctx, func(r port.Repos) error {
			_, err := r.Audit().Newest(ctx, limit)
			return err
		})
		if !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("Newest(%d) = %v, want errs.ErrInvalid", limit, err)
		}
	}
}

func auditRollsBack(t *testing.T, u port.UnitOfWork) {
	ctx := context.Background()
	err := u.Do(ctx, func(r port.Repos) error {
		if _, err := r.Audit().Append(ctx, auditRecords(t)[0]); err != nil {
			return err
		}
		return context.Canceled
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Do = %v", err)
	}
	if got := newest(t, u, 10); len(got) != 0 {
		t.Errorf("a failed Do kept %+v", got)
	}
	// The ID of the record that was not kept is not a gap.
	if got := appendAll(t, u, auditRecords(t)[:1]); got[0].ID != 1 {
		t.Errorf("the first kept record has ID %d, want 1", got[0].ID)
	}
}

func auditAppendInsideReadFails(t *testing.T, u port.UnitOfWork) {
	ctx := context.Background()
	err := u.Read(ctx, func(r port.Repos) error {
		_, err := r.Audit().Append(ctx, auditRecords(t)[0])
		return err
	})
	if err == nil {
		t.Fatal("an Append inside a Read succeeded")
	}
	if got := newest(t, u, 10); len(got) != 0 {
		t.Errorf("the Append inside a Read was kept: %+v", got)
	}
}

func auditRefusesIncomplete(t *testing.T, u port.UnitOfWork) {
	ctx := context.Background()
	forged := audit.Sealed(audit.Seal{By: audit.Agent("claude"), At: auditBase, Verdict: audit.Approved, Reason: "x", Source: audit.Written},
		audit.ActPolicyEnforce, "p", "")
	for _, bad := range []audit.Record{{}, forged} {
		err := u.Do(ctx, func(r port.Repos) error {
			_, err := r.Audit().Append(ctx, bad)
			return err
		})
		if !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("Append(%+v) = %v, want errs.ErrInvalid", bad, err)
		}
	}
	if got := newest(t, u, 10); len(got) != 0 {
		t.Errorf("a refused record was kept: %+v", got)
	}
}
