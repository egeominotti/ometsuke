package tetragonmap

import (
	"bufio"
	"errors"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/cilium/tetragon/api/v1/tetragon"
	"google.golang.org/protobuf/encoding/protojson"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

const fixture = "../../../../testdata/recordings/checkout-attack.jsonl"

// parse decodes one recorded event line.
func parse(t *testing.T, line []byte) *tetragon.GetEventsResponse {
	t.Helper()
	ev := &tetragon.GetEventsResponse{}
	if err := (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(line, ev); err != nil {
		t.Fatalf("unmarshal %s: %v", line, err)
	}
	return ev
}

// recorded returns the fixture events; recorded(t)[n-1] is line n.
func recorded(t *testing.T) []*tetragon.GetEventsResponse {
	t.Helper()
	f, err := os.Open(fixture)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var events []*tetragon.GetEventsResponse
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		events = append(events, parse(t, sc.Bytes()))
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return events
}

// entryAt maps line n of the fixture, counting from 1.
func entryAt(t *testing.T, n int) ledger.Entry {
	t.Helper()
	events := recorded(t)
	if n < 1 || n > len(events) {
		t.Fatalf("fixture has %d lines, want line %d", len(events), n)
	}
	e, err := Entry(events[n-1])
	if err != nil {
		t.Fatalf("line %d: %v", n, err)
	}
	return e
}

func TestKprobeEntry(t *testing.T) {
	e := entryAt(t, 10)
	if e.Kind != ledger.KindKprobe || e.Hook != "tcp_connect" {
		t.Errorf("kind/hook = %s/%s", e.Kind, e.Hook)
	}
	if e.Policy != "tmp-binary-connect" || e.Action != ledger.ActionSigkill {
		t.Errorf("policy/action = %s/%s", e.Policy, e.Action)
	}
	if want := []string{"severity:critical", "network"}; !slices.Equal(e.Tags, want) {
		t.Errorf("tags = %v, want %v", e.Tags, want)
	}
	if e.Severity != ledger.SeverityCritical {
		t.Errorf("severity = %v", e.Severity)
	}
	if want := []string{"tcp 172.17.0.4:41922 -> 203.0.113.7:4444"}; !slices.Equal(e.Args, want) {
		t.Errorf("args = %q, want %q", e.Args, want)
	}
	p := e.Process
	if p.PID != 52714 || p.Binary != "/tmp/.x/kworkerd" || p.Container != "9c41d07be2a1f3c5d8e0b7a6c4f2e1d" {
		t.Errorf("process = %+v", p)
	}
	if e.Node != "lab-vm-01" {
		t.Errorf("node = %q", e.Node)
	}
	if want := time.Date(2026, 11, 25, 14, 2, 11, 482e6, time.UTC); !e.At.Equal(want) || e.At.Location() != time.UTC {
		t.Errorf("at = %v, want %v", e.At, want)
	}
}

func TestExecEntries(t *testing.T) {
	events := recorded(t)

	e1 := entryAt(t, 1)
	if e1.Kind != ledger.KindExec || e1.Hook != "" {
		t.Errorf("line 1 kind/hook = %s/%q", e1.Kind, e1.Hook)
	}
	if e1.Process.Container != "" || e1.Process.UID != 0 ||
		e1.Process.Binary != "/usr/sbin/usermod" || e1.Process.Args != "-L deploy" {
		t.Errorf("line 1 process = %+v", e1.Process)
	}
	if e1.Severity != ledger.SeverityLow || len(e1.Gaps) != 0 {
		t.Errorf("line 1 severity/gaps = %v/%v", e1.Severity, e1.Gaps)
	}

	e2 := entryAt(t, 2)
	if !slices.Equal(e2.Gaps, []ledger.Gap{ledger.GapFromProcfs}) || !e2.Process.InInitTree {
		t.Errorf("line 2 gaps/init = %v/%v", e2.Gaps, e2.Process.InInitTree)
	}
	if want := time.Date(2026, 11, 25, 13, 59, 12, 4e6, time.UTC); !e2.Process.Started.Equal(want) {
		t.Errorf("line 2 started = %v", e2.Process.Started)
	}

	if g := entryAt(t, 3).Gaps; !slices.Equal(g, []ledger.Gap{ledger.GapTruncated}) {
		t.Errorf("line 3 gaps = %v", g)
	}
	e5 := entryAt(t, 5)
	if !slices.Equal(e5.Gaps, []ledger.Gap{ledger.GapParentMissing}) {
		t.Errorf("line 5 gaps = %v", e5.Gaps)
	}

	e9 := entryAt(t, 9)
	if want := events[8].GetProcessExec().GetProcess().GetExecId(); string(e9.Process.ExecID) != want {
		t.Errorf("line 9 exec id = %q, want %q", e9.Process.ExecID, want)
	}
	if e9.Process.Parent != e5.Process.ExecID {
		t.Errorf("line 9 parent = %q, want line 5 exec id %q", e9.Process.Parent, e5.Process.ExecID)
	}
}

func TestExitEntry(t *testing.T) {
	e := entryAt(t, 11)
	if e.Kind != ledger.KindExit || e.ExitSignal != "SIGKILL" {
		t.Errorf("kind/signal = %s/%q", e.Kind, e.ExitSignal)
	}
}

func TestNotProcessEvent(t *testing.T) {
	ev := parse(t, []byte(`{"process_throttle":{"type":"THROTTLE_START","cgroup":"/sys/fs/cgroup/x"},"node_name":"lab-vm-01","time":"2026-11-25T14:03:00Z"}`))
	if _, err := Entry(ev); !errors.Is(err, ErrNotProcessEvent) {
		t.Errorf("err = %v, want ErrNotProcessEvent", err)
	}
}

func TestGaps(t *testing.T) {
	tests := []struct {
		flags string
		want  []ledger.Gap
	}{
		{"execve clone", nil},
		{"procFS miss truncArgs", []ledger.Gap{ledger.GapTruncated, ledger.GapParentMissing, ledger.GapFromProcfs}},
		{"errorArgs errorCWD", []ledger.Gap{ledger.GapReadError}},
		{"unknown", []ledger.Gap{ledger.GapProcessUnknown}},
		{"truncArgs truncFilename", []ledger.Gap{ledger.GapTruncated}},
	}
	for _, tt := range tests {
		if got := gaps(tt.flags); !slices.Equal(got, tt.want) {
			t.Errorf("gaps(%q) = %v, want %v", tt.flags, got, tt.want)
		}
	}
}

func TestArgumentText(t *testing.T) {
	tests := []struct {
		name string
		arg  *tetragon.KprobeArgument
		want string
	}{
		{"string", &tetragon.KprobeArgument{Arg: &tetragon.KprobeArgument_StringArg{StringArg: "abc"}}, "abc"},
		{"int", &tetragon.KprobeArgument{Arg: &tetragon.KprobeArgument_IntArg{IntArg: -7}}, "-7"},
		{"uint", &tetragon.KprobeArgument{Arg: &tetragon.KprobeArgument_UintArg{UintArg: 7}}, "7"},
		{"long", &tetragon.KprobeArgument{Arg: &tetragon.KprobeArgument_LongArg{LongArg: -1 << 40}}, "-1099511627776"},
		{"size", &tetragon.KprobeArgument{Arg: &tetragon.KprobeArgument_SizeArg{SizeArg: 4096}}, "4096"},
		{"file", &tetragon.KprobeArgument{Arg: &tetragon.KprobeArgument_FileArg{FileArg: &tetragon.KprobeFile{Path: "/etc/passwd"}}}, "/etc/passwd"},
		{"path", &tetragon.KprobeArgument{Arg: &tetragon.KprobeArgument_PathArg{PathArg: &tetragon.KprobePath{Path: "/tmp/x"}}}, "/tmp/x"},
		{"other", &tetragon.KprobeArgument{Arg: &tetragon.KprobeArgument_SyscallId{SyscallId: &tetragon.SyscallId{Id: 59}}}, `{"syscallId":{"id":59}}`},
	}
	for _, tt := range tests {
		if got := argText(tt.arg); got != tt.want {
			t.Errorf("%s: argText = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestHooksAndPolicyKinds(t *testing.T) {
	proc := &tetragon.Process{ExecId: "x", Binary: "/bin/x"}
	tests := []struct {
		name     string
		set      func(*tetragon.GetEventsResponse)
		kind     ledger.Kind
		hook     string
		policy   string
		action   ledger.Action
		wantArgs int
	}{
		{"tracepoint", func(e *tetragon.GetEventsResponse) {
			e.Event = &tetragon.GetEventsResponse_ProcessTracepoint{ProcessTracepoint: &tetragon.ProcessTracepoint{
				Process: proc, Subsys: "sched", Event: "sched_process_exec", PolicyName: "p", Action: tetragon.KprobeAction_KPROBE_ACTION_POST,
				Args: []*tetragon.KprobeArgument{{Arg: &tetragon.KprobeArgument_StringArg{StringArg: "a"}}}}}
		}, ledger.KindTracepoint, "sched/sched_process_exec", "p", ledger.ActionPost, 1},
		{"uprobe", func(e *tetragon.GetEventsResponse) {
			e.Event = &tetragon.GetEventsResponse_ProcessUprobe{ProcessUprobe: &tetragon.ProcessUprobe{
				Process: proc, Path: "/lib/libc.so", Symbol: "malloc", Action: tetragon.KprobeAction_KPROBE_ACTION_UNKNOWN}}
		}, ledger.KindUprobe, "/lib/libc.so:malloc", "", ledger.ActionNone, 0},
		{"lsm", func(e *tetragon.GetEventsResponse) {
			e.Event = &tetragon.GetEventsResponse_ProcessLsm{ProcessLsm: &tetragon.ProcessLsm{
				Process: proc, FunctionName: "bprm_check_security", Action: tetragon.KprobeAction_KPROBE_ACTION_OVERRIDE}}
		}, ledger.KindLSM, "bprm_check_security", "", ledger.ActionOverride, 0},
		{"usdt", func(e *tetragon.GetEventsResponse) {
			e.Event = &tetragon.GetEventsResponse_ProcessUsdt{ProcessUsdt: &tetragon.ProcessUsdt{
				Process: proc, Provider: "prov", Name: "probe", Action: tetragon.KprobeAction_KPROBE_ACTION_NOPOST}}
		}, ledger.KindUSDT, "prov:probe", "", ledger.ActionNoPost, 0},
		{"loader", func(e *tetragon.GetEventsResponse) {
			e.Event = &tetragon.GetEventsResponse_ProcessLoader{ProcessLoader: &tetragon.ProcessLoader{Process: proc, Path: "/lib/x.so"}}
		}, ledger.KindLoader, "/lib/x.so", "", ledger.ActionNone, 0},
	}
	for _, tt := range tests {
		ev := &tetragon.GetEventsResponse{NodeName: "n", Time: parse(t, []byte(`{"time":"2026-11-25T14:03:00Z"}`)).GetTime()}
		tt.set(ev)
		e, err := Entry(ev)
		if err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		if e.Kind != tt.kind || e.Hook != tt.hook || e.Policy != tt.policy || e.Action != tt.action || len(e.Args) != tt.wantArgs {
			t.Errorf("%s: got kind=%s hook=%q policy=%q action=%q args=%d", tt.name, e.Kind, e.Hook, e.Policy, e.Action, len(e.Args))
		}
	}
}

func TestMissingTimeIsInvalid(t *testing.T) {
	ev := &tetragon.GetEventsResponse{NodeName: "n", Event: &tetragon.GetEventsResponse_ProcessExec{
		ProcessExec: &tetragon.ProcessExec{Process: &tetragon.Process{ExecId: "x"}}}}
	if _, err := Entry(ev); err == nil {
		t.Error("want an error for a zero time")
	}
}
