package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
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
