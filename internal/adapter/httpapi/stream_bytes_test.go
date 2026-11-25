package httpapi

import (
	"bufio"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// TestStreamWritesEachEntryAsEncodingJSONDoes checks the bytes of entries in
// a row, a long one before a short one, with text that is not UTF-8 and the
// JavaScript line separators: the same data line as json.Marshal, each.
func TestStreamWritesEachEntryAsEncodingJSONDoes(t *testing.T) {
	srv, sub := streamServer(t)
	at := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	long := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindKprobe, Exec: "exec-1", Binary: "/bin/sh", Hook: "tcp_connect", At: at})
	long.Args = []string{strings.Repeat("x", 4096), "a\xffb", "  ", "<&>"}
	short := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "exec-2", Binary: "/bin/true", At: at.Add(time.Second)})
	sub.Send(long)
	sub.Send(short)

	r := bufio.NewReader(openStream(t, timeout(t), srv).Body)
	for _, e := range []ledger.Entry{long, short} {
		want, err := json.Marshal(apitypes.FromEntry(e))
		if err != nil {
			t.Fatal(err)
		}
		if ev := nextEvent(t, r); ev.name != "entry" || len(ev.data) != 1 || ev.data[0] != string(want) {
			t.Fatalf("event = %+v, want one entry with data %s", ev, want)
		}
	}
}
