package cases

import (
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"testing"
)

func TestCaseWordsPreserveCommandAndEscapeOnlyLinks(t *testing.T) {
	c := casework.Case{ID: 1, Graph: "parent", Container: "a/b", Process: "p/q=", Propose: decision.ProposeReview}
	if got := lineageTo(c); got != "/tree/a%2Fb?process=p%2Fq%3D" {
		t.Errorf("lineage %q", got)
	}
	if got := fallbackTitle(c); got != "Graph parent proposes to keep observing" {
		t.Errorf("title %q", got)
	}
	if got := caseID(c.ID); got != "0001" {
		t.Errorf("id %q", got)
	}
	if got := waitingClause(2); len(got) != 1 || got[0].Text != "Two are waiting for your seal." || got[0].To != "/decisions" {
		t.Errorf("clause %+v", got)
	}
	if got := waitingClause(0).Plain(); got != "Nothing is waiting for your seal." {
		t.Errorf("empty clause %q", got)
	}
}
