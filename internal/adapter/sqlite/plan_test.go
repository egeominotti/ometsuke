package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// plan returns the query plan SQLite chooses for query on a new ledger.
func plan(t *testing.T, query string, args ...any) string {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "ometsuke.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	rows, err := s.db.QueryContext(context.Background(), "EXPLAIN QUERY PLAN "+query, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var steps []string
	for rows.Next() {
		var id, parent, unused int
		var detail string
		if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
			t.Fatal(err)
		}
		steps = append(steps, detail)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return strings.Join(steps, "; ")
}

func TestEntryPaginationSeeksToCursor(t *testing.T) {
	q := ledger.Query{Limit: 100, Before: &ledger.Cursor{At: time.Unix(100, 0), ID: "entry"}}
	where, args := listFilter(q)
	got := plan(t, "SELECT "+entryColumns+" FROM entries"+where+" ORDER BY at DESC, id DESC LIMIT ?", append(args, q.Limit+1)...)
	if !strings.Contains(got, "SEARCH entries USING INDEX entries_at_id") || strings.Contains(got, "TEMP B-TREE") {
		t.Fatalf("pagination must seek to the cursor and read in order: %s", got)
	}
}

func TestAuditExportSeeksWithinTimestampTies(t *testing.T) {
	got := plan(t, exportAfter, 60000, 10, 59000, 128)
	if !strings.Contains(got, "at=? AND id>?") || strings.Contains(got, "TEMP B-TREE") {
		t.Fatalf("export page should seek past earlier IDs at the same timestamp: %s", got)
	}
}

func TestUncertainEmailReadsUseThePartialIndex(t *testing.T) {
	for _, got := range []string{plan(t, hasUncertainEmail), plan(t, listUncertainEmails, "cursor", 51)} {
		if !strings.Contains(got, "alert_uncertain_email") || strings.Contains(got, "TEMP B-TREE") {
			t.Fatalf("uncertain email query should read the partial index in order: %s", got)
		}
	}
}

// TestTreeQueryReadsOnlyWhatItReturns: the process tree's query walks an
// index in the order it returns, so a container with tens of thousands of
// processes costs the limit, not a sort of them all.
func TestTreeQueryReadsOnlyWhatItReturns(t *testing.T) {
	got := plan(t, byContainer, "c1", 2001)
	if strings.Contains(got, "TEMP B-TREE") || !strings.Contains(got, "processes_container_started") {
		t.Fatalf("plan = %q, want a search of processes_container_started without a temporary b-tree", got)
	}
}

// TestContainerListSeeksDistinctIDs: listing containers seeks each distinct
// container ID of the processes in an index instead of scanning every
// process.
func TestContainerListSeeksDistinctIDs(t *testing.T) {
	got := plan(t, listContainers)
	if strings.Contains(got, "SCAN processes") || !strings.Contains(got, "SEARCH processes USING COVERING INDEX processes_container_started") {
		t.Fatalf("plan = %q, want covering index searches of processes, never a scan", got)
	}
}

func TestRecordedCaseRouteSeeksByGraphAndRevision(t *testing.T) {
	g := plan(t, "SELECT id,propose,route FROM cases WHERE graph=? AND revision=? ORDER BY opened_at DESC,id DESC", "g", 1)
	if strings.Contains(g, "TEMP B-TREE") || !strings.Contains(g, "SEARCH cases USING INDEX cases_by_graph_revision") {
		t.Fatalf("case route plan: %s", g)
	}
}

func TestProcessEvidenceUsesTheEntryAndCitationIndexes(t *testing.T) {
	got := plan(t, newestIDWithProcessEvidence, "process")
	for _, seek := range []string{
		"SEARCH e USING COVERING INDEX entries_process_at",
		"SEARCH ce USING PRIMARY KEY (entry=?)",
		"SEARCH c USING INTEGER PRIMARY KEY",
	} {
		if !strings.Contains(got, seek) {
			t.Fatalf("missing %q in process evidence plan: %s", seek, got)
		}
	}
}

func TestContainerAndPolicyListReadInOrderWithoutTempBTree(t *testing.T) {
	for _, tc := range []struct {
		name  string
		query ledger.Query
		index string
	}{
		{"container", ledger.Query{Limit: 100, Container: "c1"}, "entries_container_at"},
		{"policy", ledger.Query{Limit: 100, Policy: "p1"}, "entries_policy_at"},
		{"node", ledger.Query{Limit: 100, Node: "edge-01"}, "entries_node_at_id"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			where, args := listFilter(tc.query)
			got := plan(t, "SELECT "+entryColumns+" FROM entries"+where+" ORDER BY at DESC, id DESC LIMIT ?", append(args, tc.query.Limit+1)...)
			if !strings.Contains(got, tc.index) || strings.Contains(got, "TEMP B-TREE") {
				t.Fatalf("%s list plan must read %s in order without temp b-tree: %s", tc.name, tc.index, got)
			}
		})
	}
}

func TestHighSeverityAndKprobeListUsePartialIndexes(t *testing.T) {
	for _, tc := range []struct {
		name  string
		query ledger.Query
		index string
	}{
		{"high", ledger.Query{Limit: 100, MinSeverity: ledger.SeverityHigh}, "entries_high_at_id"},
		{"kprobe", ledger.Query{Limit: 100, Kinds: []ledger.Kind{ledger.KindKprobe}}, "entries_signal_kind_at_id"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			where, args := listFilter(tc.query)
			got := plan(t, "SELECT "+entryColumns+" FROM entries"+where+" ORDER BY at DESC, id DESC LIMIT ?", append(args, tc.query.Limit+1)...)
			if !strings.Contains(got, tc.index) || strings.Contains(got, "TEMP B-TREE") {
				t.Fatalf("%s list plan must use %s without temp b-tree: %s", tc.name, tc.index, got)
			}
		})
	}
}
