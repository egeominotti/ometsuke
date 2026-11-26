package ledger_test

import (
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"maps"
	"testing"
)

func TestRelatedStaysInTheSession(t *testing.T) {
	var ps []ledger.Process
	for _, x := range []struct {
		id, parent ledger.ExecID
		c          ledger.ContainerID
	}{{"host", "", ""}, {"sh", "host", "web"}, {"copy", "sh", "web"}, {"exec", "sh", "web"}, {"thread", "exec", "web"}, {"other", "host", "web"}, {"foreign", "sh", "db"}} {
		ps = append(ps, ledger.Process{ExecID: x.id, Parent: x.parent, Container: x.c})
	}
	for id, want := range map[ledger.ExecID]map[ledger.ExecID]bool{"exec": {"sh": true, "copy": true, "exec": true, "thread": true}, "other": {"other": true}, "unknown": {"unknown": true}} {
		if got := ledger.Related(ps, id); !maps.Equal(got, want) {
			t.Errorf("%s: got %v want %v", id, got, want)
		}
	}
}

func TestUnknownExecDoesNotAcquireAnOrphanTree(t *testing.T) {
	ps := []ledger.Process{{ExecID: "orphan", Parent: "missing"}}
	if got := ledger.Related(ps, "missing"); !maps.Equal(got, map[ledger.ExecID]bool{"missing": true}) {
		t.Fatalf("unknown process acquired unrelated descendants: %v", got)
	}
}
