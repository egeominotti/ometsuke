package cases_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/cases"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
	"github.com/egeominotti/ometsuke/internal/domain/proposal"
)

func TestDeskDraftPolicyBuildsSchemaValidUnprovenDraft(t *testing.T) {
	store := porttest.NewStore()
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	execEntry := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "e1", Binary: "/tmp/implant", At: now})
	fileEntry := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindKprobe, Exec: "e2", Binary: "/usr/bin/cat", Hook: "security_file_open", At: now.Add(time.Second)})
	fileEntry.Args = []string{"/etc/shadow"}
	fileEntry.ResolvedFileOpen = true

	var connCaseID, fileCaseID, emptyCaseID int
	if err := store.Do(t.Context(), func(r port.Repos) error {
		if err := porttest.AddEntries(t.Context(), r.Entries(), execEntry, fileEntry); err != nil {
			return err
		}
		var err error
		if connCaseID, err = r.Cases().Add(t.Context(), casework.Case{State: casework.Waiting, Graph: "exec-in-container", Revision: 1, Container: "c1", OpenedAt: now, Evidence: []ledger.EntryID{execEntry.ID}}); err != nil {
			return err
		}
		if fileCaseID, err = r.Cases().Add(t.Context(), casework.Case{State: casework.Waiting, Graph: "exec-in-container", Revision: 1, Container: "c2", OpenedAt: now, Evidence: []ledger.EntryID{execEntry.ID, fileEntry.ID}}); err != nil {
			return err
		}
		if emptyCaseID, err = r.Cases().Add(t.Context(), casework.Case{State: casework.Waiting, Graph: "exec-in-container", Revision: 1, Container: "c3", OpenedAt: now}); err != nil {
			return err
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	schema := porttest.NewPolicySchema()
	for _, tc := range []struct{ name, activity, target string }{
		{"ometsuke-case-0001-watch", "connections", "/tmp/implant"},
		{"ometsuke-case-0002-watch", "files", "/etc/shadow"},
	} {
		y, err := proposal.WatchPolicyYAML(tc.name, tc.activity, tc.target)
		if err != nil {
			t.Fatal(err)
		}
		schema.Accept(policy.Spec{Name: tc.name, Text: y, DeclaredMode: policy.Watch}, y)
	}
	svc := cases.New(store, func() time.Time { return now }, "ada", nil, cases.Options{Schema: schema})
	desk := cases.NewDesk(svc, nil, false)

	d1, err := desk.DraftPolicy(t.Context(), connCaseID)
	if err != nil {
		t.Fatalf("conn DraftPolicy: %v", err)
	}
	if d1.Mode != "monitor" || d1.Standing != "unproven" || d1.Activity != "connections" || d1.Target != "/tmp/implant" || len(d1.Problems) != 0 {
		t.Fatalf("unexpected conn draft: %+v", d1)
	}
	if !strings.Contains(d1.YAML, "call: tcp_connect") || !strings.Contains(d1.YAML, `"/tmp/implant"`) {
		t.Fatalf("unexpected YAML:\n%s", d1.YAML)
	}

	d2, err := desk.DraftPolicy(t.Context(), fileCaseID)
	if err != nil {
		t.Fatalf("file DraftPolicy: %v", err)
	}
	if d2.Activity != "files" || d2.Target != "/etc/shadow" || len(d2.Problems) != 0 || !strings.Contains(d2.YAML, "call: security_file_open") {
		t.Fatalf("unexpected file draft: %+v", d2)
	}

	if _, err := desk.DraftPolicy(t.Context(), emptyCaseID); !errors.Is(err, errs.ErrConflict) {
		t.Fatalf("empty evidence draft = %v, want ErrConflict", err)
	}
}
