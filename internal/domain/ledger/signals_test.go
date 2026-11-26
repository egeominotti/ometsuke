package ledger

import (
	"slices"
	"testing"
	"time"
)

func TestSignalIDChangesWhenItsConnectionEvidenceChanges(t *testing.T) {
	start := Entry{ID: "start", Node: "host", Kind: KindExec, At: time.Unix(1, 0), Process: ProcessRef{ExecID: "exec", Binary: "/tmp/client"}}
	first := start
	first.ID, first.Kind, first.Hook, first.At = "first", KindKprobe, "tcp_connect", time.Unix(2, 0)
	next := first
	next.ID, next.At = "next", time.Unix(3, 0)

	before := ThreatSignals([]Entry{start, first})
	after := ThreatSignals([]Entry{next, first, start})
	if len(before) != 1 || len(after) != 1 || !slices.Equal(after[0].Entries, []EntryID{"start", "next"}) {
		t.Fatal("expected one finding with the latest connection as its second reference")
	}
	if before[0].ID() == after[0].ID() {
		t.Fatal("the old selection now identifies different connection evidence")
	}
}

func TestObservedThreatSignalsNeedACompleteMatchingProcessIdentity(t *testing.T) {
	start := Entry{ID: "s", Node: "one", Kind: KindExec, At: time.Unix(1, 0), Process: ProcessRef{ExecID: "instance", Binary: "/tmp/worker"}}
	net := start
	net.ID, net.Kind, net.Hook, net.At = "n", KindKprobe, "tcp_connect", time.Unix(2, 0)
	file := net
	file.ResolvedFileOpen = true
	file.ID, file.Hook, file.Args = "f", "security_file_open", []string{"/etc/shadow"}
	for _, reverse := range []bool{false, true} {
		rows := []Entry{start, net, file}
		if reverse {
			slices.Reverse(rows)
		}
		got := ThreatSignals(rows)
		if len(got) != 2 || got[0].Kind != SignalTemporaryTCP || got[0].Target != "/tmp/worker" || !slices.Equal(got[0].Entries, []EntryID{"s", "n"}) || got[1].Kind != SignalCredentialOpen || got[1].Target != "/etc/shadow" {
			t.Fatalf("unexpected signals: %+v", got)
		}
	}
	for _, change := range []func(*Entry){
		func(e *Entry) { e.Node = "other" }, func(e *Entry) { e.Process.ExecID = "another" }, func(e *Entry) { e.At = time.Unix(0, 0) }, func(e *Entry) { e.Process.Binary = "/tmp/different" }, func(e *Entry) { e.Gaps = []Gap{GapTruncated} },
	} {
		other := net
		change(&other)
		got := ThreatSignals([]Entry{start, other})
		if len(got) != 1 || got[0].Kind != SignalTemporaryExec {
			t.Fatalf("linked unrelated observations: %+v", got)
		}
	}
	start.Gaps = []Gap{GapFromProcfs}
	file.Args = []string{"/etc/shadow.backup"}
	if got := ThreatSignals([]Entry{start, net, file}); len(got) != 0 {
		t.Fatalf("inferred activity from a snapshot or partial path: %+v", got)
	}
}
