package porttest

import (
	"context"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// fullEntry returns an entry with every field set, At carrying nanoseconds.
func fullEntry(t *testing.T) ledger.Entry {
	t.Helper()
	at := epoch.Add(1234567 * time.Nanosecond)
	e, err := ledger.NewEntry(ledger.EntryFields{
		At:   at,
		Node: "node-1",
		Kind: ledger.KindKprobe,
		Process: ledger.ProcessRef{
			ExecID:     "exec-1",
			Parent:     "exec-0",
			PID:        4242,
			UID:        1000,
			AUID:       new(uint32(4294967295)),
			Binary:     "/usr/bin/curl",
			Args:       "-s http://example.test/?a=b&c=d",
			Cwd:        "/srv/app dir",
			Container:  "c1",
			InInitTree: true,
			Started:    at.Add(-time.Minute + 7*time.Nanosecond),
		},
		ResolvedFileOpen: true,
		Hook:             "security_file_open",
		Args:             []string{"/etc/shadow", "O_RDONLY"},
		Policy:           "deny-shadow",
		Tags:             []string{"severity:high", "credential-access"},
		Action:           ledger.ActionSigkill,
		Gaps:             []ledger.Gap{ledger.GapTruncated, ledger.GapParentMissing},
		ExitSignal:       "SIGKILL",
		ExitStatus:       new(uint32(137)),
	})
	if err != nil {
		t.Fatalf("NewEntry: %v", err)
	}
	return e
}

func fullProcess() ledger.Process {
	started := epoch.Add(-time.Hour + 3*time.Nanosecond)
	return ledger.Process{
		ExecID: "exec-1", Parent: "exec-0", PID: 4242, UID: 1000, AUID: new(uint32(1000)),
		Binary: "/usr/bin/curl", Args: "-s http://example.test", Cwd: "/home/u",
		Container: "c1", InInitTree: true, Started: started,
		ExecSeen:   true,
		Exited:     started.Add(90*time.Second + 5*time.Nanosecond),
		ExitSignal: "SIGKILL",
		ExitStatus: new(uint32(0)),
		ReplacedBy: "exec-2",
	}
}

func roundTrip(t *testing.T, u port.UnitOfWork) {
	e, p, c := fullEntry(t), fullProcess(), ledger.Container{ID: "c1", Name: "web", Image: "nginx:1.27"}
	do(t, u, func(ctx context.Context, r port.Repos) error {
		if _, err := r.Entries().Add(ctx, e); err != nil {
			return err
		}
		if err := r.Processes().Upsert(ctx, []ledger.Process{p}); err != nil {
			return err
		}
		return r.Containers().Put(ctx, c)
	})
	// list opens its own Do, so it runs outside the read below.
	page := list(t, u, ledger.Query{})
	if len(page.Entries) != 1 {
		t.Fatalf("List = %v, want one entry", ids(page.Entries))
	}
	diffEntry(t, "List", page.Entries[0], e)
	do(t, u, func(ctx context.Context, r port.Repos) error {
		got, err := r.Entries().Get(ctx, e.ID)
		if err != nil {
			t.Fatalf("Entries().Get: %v", err)
		}
		diffEntry(t, "Get", got, e)
		gp, err := r.Processes().Get(ctx, p.ExecID)
		if err != nil {
			t.Fatalf("Processes().Get: %v", err)
		}
		diffProcess(t, "Processes().Get", gp, p)
		byc, err := r.Processes().ByContainer(ctx, p.Container, 10)
		if err != nil || len(byc) != 1 {
			t.Fatalf("ByContainer = %v, %v, want one process", byc, err)
		}
		diffProcess(t, "ByContainer", byc[0], p)
		gc, err := r.Containers().Get(ctx, c.ID)
		if err != nil || gc != c {
			t.Errorf("Containers().Get = %+v, %v, want %+v", gc, err, c)
		}
		return nil
	})
}

// diffEntry reports every field of got that differs from want.
func diffEntry(t *testing.T, where string, got, want ledger.Entry) {
	t.Helper()
	bad := func(field string) { t.Errorf("%s: entry %s = differs: got %+v, want %+v", where, field, got, want) }
	if got.ID != want.ID {
		bad("ID")
	}
	if got.Severity != want.Severity {
		bad("Severity")
	}
	if !got.At.Equal(want.At) {
		bad("At")
	}
	if got.Node != want.Node {
		bad("Node")
	}
	if got.Kind != want.Kind {
		bad("Kind")
	}
	if got.Hook != want.Hook {
		bad("Hook")
	}
	if got.Policy != want.Policy {
		bad("Policy")
	}
	if got.Action != want.Action {
		bad("Action")
	}
	if got.ExitSignal != want.ExitSignal {
		bad("ExitSignal")
	}
	if !sameUint(got.ExitStatus, want.ExitStatus) {
		bad("ExitStatus")
	}
	if !slices.Equal(got.Args, want.Args) {
		bad("Args")
	}
	if !slices.Equal(got.Tags, want.Tags) {
		bad("Tags")
	}
	if !slices.Equal(got.Gaps, want.Gaps) {
		bad("Gaps")
	}
	diffProcessRef(t, where+" entry", got.Process, want.Process)
}

// diffProcess reports every field of got that differs from want.
func diffProcess(t *testing.T, where string, got, want ledger.Process) {
	t.Helper()
	diffProcessRef(t, where, got.ProcessRef, want.ProcessRef)
	if !got.Exited.Equal(want.Exited) {
		t.Errorf("%s: Exited = %v, want %v", where, got.Exited, want.Exited)
	}
	if got.ExitSignal != want.ExitSignal {
		t.Errorf("%s: ExitSignal = %q, want %q", where, got.ExitSignal, want.ExitSignal)
	}
	if !sameUint(got.ExitStatus, want.ExitStatus) {
		t.Errorf("%s: ExitStatus = %s, want %s", where, uintText(got.ExitStatus), uintText(want.ExitStatus))
	}
	if got.ReplacedBy != want.ReplacedBy || got.ExecSeen != want.ExecSeen {
		t.Errorf("%s: ReplacedBy, ExecSeen = %q, %v, want %q, %v", where, got.ReplacedBy, got.ExecSeen, want.ReplacedBy, want.ExecSeen)
	}
}

func diffProcessRef(t *testing.T, where string, got, want ledger.ProcessRef) {
	t.Helper()
	same := got.ExecID == want.ExecID && got.Parent == want.Parent && got.PID == want.PID &&
		got.UID == want.UID && got.Binary == want.Binary && got.Args == want.Args &&
		got.Container == want.Container && got.InInitTree == want.InInitTree &&
		got.Cwd == want.Cwd && sameUint(got.AUID, want.AUID)
	if !same {
		t.Errorf("%s: process ref = %+v, want %+v", where, got, want)
	}
	if !got.Started.Equal(want.Started) {
		t.Errorf("%s: Started = %v, want %v", where, got.Started, want.Started)
	}
}

// sameUint reports whether two optional numbers are both absent or equal.
func sameUint(a, b *uint32) bool {
	return (a == nil) == (b == nil) && (a == nil || *a == *b)
}

func uintText(p *uint32) string {
	if p == nil {
		return "nil"
	}
	return strconv.FormatUint(uint64(*p), 10)
}

// roundTripAbsent checks that absent optional fields read back absent, not
// as zero, while a stored zero reads back as zero.
func roundTripAbsent(t *testing.T, u port.UnitOfWork) {
	bare := MakeEntry(t, Spec{Kind: ledger.KindKprobe, Exec: "e1", Hook: "h", At: epoch})
	zero := MakeEntry(t, Spec{Kind: ledger.KindExit, Exec: "e2", At: epoch.Add(time.Second)})
	zero.ExitStatus, zero.Process.AUID = new(uint32(0)), new(uint32(0))
	procs := []ledger.Process{
		{ExecID: "e1"},
		{ExecID: "e2", AUID: new(uint32(0)), Exited: epoch, ExitStatus: new(uint32(0))},
	}
	do(t, u, func(ctx context.Context, r port.Repos) error {
		if err := AddEntries(ctx, r.Entries(), bare, zero); err != nil {
			return err
		}
		return r.Processes().Upsert(ctx, procs)
	})
	do(t, u, func(ctx context.Context, r port.Repos) error {
		for _, want := range []ledger.Entry{bare, zero} {
			got, err := r.Entries().Get(ctx, want.ID)
			if err != nil {
				t.Fatalf("Entries().Get: %v", err)
			}
			diffEntry(t, "Get "+string(want.Process.ExecID), got, want)
		}
		for _, want := range procs {
			got, err := r.Processes().Get(ctx, want.ExecID)
			if err != nil {
				t.Fatalf("Processes().Get: %v", err)
			}
			diffProcess(t, "Get "+string(want.ExecID), got, want)
		}
		return nil
	})
}
