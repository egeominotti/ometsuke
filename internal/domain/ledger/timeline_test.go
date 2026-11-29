package ledger_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestBuildIncidentTimelinesCorrelatesKillChainAndMITRE(t *testing.T) {
	t0 := time.Date(2026, 11, 29, 14, 0, 0, 0, time.UTC)
	cid := ledger.ContainerID("95832f7ff52a1111222233334444555")
	makeEntry := func(off time.Duration, kind ledger.Kind, bin, hook, pol string, args ...string) ledger.Entry {
		e, err := ledger.NewEntry(ledger.EntryFields{
			At:     t0.Add(off),
			Node:   "ometsuke-lab",
			Kind:   kind,
			Hook:   hook,
			Policy: pol,
			Args:   args,
			Process: ledger.ProcessRef{
				ExecID:    ledger.ExecID("exec-" + off.String()),
				PID:       1234,
				Binary:    bin,
				Container: cid,
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		return e
	}

	entries := []ledger.Entry{
		makeEntry(1*time.Second, ledger.KindExec, "/tmp/.x/stage2", "", ""),
		makeEntry(2*time.Second, ledger.KindKprobe, "/usr/bin/python3", "__x64_sys_memfd_create", "ometsuke-fileless-memfd-exec"),
		makeEntry(3*time.Second, ledger.KindKprobe, "/usr/bin/head", "security_file_open", "ometsuke-credential-theft", "/etc/shadow"),
		makeEntry(4*time.Second, ledger.KindKprobe, "/tmp/.x/stage2", "tcp_connect", "ometsuke-cloud-metadata-access", "169.254.169.254:80"),
	}
	stories := ledger.BuildIncidentTimelines(entries, map[ledger.ContainerID]string{cid: "checkout-api-prod"})
	if len(stories) != 1 {
		t.Fatalf("stories = %d, want 1", len(stories))
	}
	st := stories[0]
	if st.Scope != "checkout-api-prod" || st.Severity != "critical" {
		t.Fatalf("unexpected story header: scope=%q severity=%q", st.Scope, st.Severity)
	}
	if len(st.Tactics) < 3 || len(st.Techniques) < 4 {
		t.Fatalf("expected multi-tactic kill chain, got tactics=%v techniques=%v", st.Tactics, st.Techniques)
	}
	if !strings.Contains(st.MarkdownReport, "T1620") || !strings.Contains(st.MarkdownReport, "T1552.005") {
		t.Fatalf("markdown report missing MITRE IDs:\n%s", st.MarkdownReport)
	}
}
