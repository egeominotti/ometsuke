package ledger

import (
	"strings"
	"testing"
)

func TestSocketResponseRequiresCorrelatedEvidenceAndAnExactTemporaryPath(t *testing.T) {
	target := "/var/tmp/operator \"test\"/client"
	s := ThreatSignal{Kind: SignalTemporaryTCP, Target: target, Entries: []EntryID{"start", "connect"}}
	d := s.SocketResponse()
	if d == nil || !strings.HasPrefix(d.Name, "protect-connect-") || !strings.Contains(d.Text, `values: ["/var/tmp/operator \"test\"/client"]`) || !strings.Contains(d.Text, "security_socket_connect") || !strings.Contains(d.Text, "Override") || !strings.Contains(d.Text, "value: monitor") {
		t.Fatal("missing the scoped, initially monitored connection policy")
	}
	for _, invalid := range []ThreatSignal{
		{Kind: SignalTemporaryExec, Target: target, Entries: s.Entries},
		{Kind: SignalTemporaryTCP, Target: target, Entries: []EntryID{"start"}},
		{Kind: SignalTemporaryTCP, Target: "/tmp/../bin/sh", Entries: s.Entries},
		{Kind: SignalTemporaryTCP, Target: "/usr/bin/sh", Entries: s.Entries},
		{Kind: SignalTemporaryTCP, Target: "/tmp/invalid\nclient", Entries: s.Entries},
		{Kind: SignalTemporaryTCP, Target: "/tmp/" + strings.Repeat("x", 252), Entries: s.Entries},
	} {
		if invalid.SocketResponse() != nil {
			t.Error("off-scope or incomplete evidence produced a response policy")
		}
	}
}
