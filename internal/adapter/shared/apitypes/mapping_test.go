package apitypes_test

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

var at = time.Date(2026, 11, 25, 10, 0, 0, 123456789, time.UTC)

// fields marshals v and returns its top-level properties as raw JSON.
func fields(t *testing.T, v any) map[string]string {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal %T: %v", v, err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("unmarshal %s: %v", data, err)
	}
	out := make(map[string]string, len(raw))
	for k, v := range raw {
		out[k] = string(v)
	}
	return out
}

func TestCursorRoundTrip(t *testing.T) {
	c := ledger.Cursor{At: at, ID: "0123456789abcdef"}
	s := apitypes.EncodeCursor(c)
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		t.Fatalf("cursor %q is not base64url without padding: %v", s, err)
	}
	if want := "1795600800123456789:0123456789abcdef"; string(raw) != want {
		t.Fatalf("cursor holds %q, want %q", raw, want)
	}
	got, err := apitypes.DecodeCursor(s)
	if err != nil {
		t.Fatalf("DecodeCursor(%q): %v", s, err)
	}
	if !got.At.Equal(c.At) || got.ID != c.ID {
		t.Fatalf("round trip gave %+v, want %+v", got, c)
	}
}

func TestDecodeCursorRejectsGarbage(t *testing.T) {
	b64 := base64.RawURLEncoding.EncodeToString
	for _, s := range []string{
		"!!!",
		"",
		b64([]byte("no separator")),
		b64([]byte("soon:0123")),
		b64([]byte("123:")),
	} {
		if _, err := apitypes.DecodeCursor(s); !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("DecodeCursor(%q) error = %v, want errs.ErrInvalid", s, err)
		}
	}
}

func TestFromEntryUsesEmptyArrays(t *testing.T) {
	e := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "exec-1", Binary: "/bin/sh", At: at})
	e.Args, e.Tags, e.Gaps = nil, nil, nil
	got := fields(t, apitypes.FromEntry(e))
	for _, name := range []string{"args", "tags", "gaps"} {
		if got[name] != "[]" {
			t.Errorf("%s = %s, want []", name, got[name])
		}
	}
}

func TestFromEntryCopiesFields(t *testing.T) {
	e := porttest.MakeEntry(t, porttest.Spec{
		Kind: ledger.KindKprobe, Exec: "exec-1", Parent: "exec-0", PID: 42,
		Binary: "/usr/bin/curl", Args: "-s http://x", Container: "c1", At: at,
		Hook: "tcp_connect", Policy: "net", Tags: []string{"severity:critical"},
		Action: ledger.ActionSigkill,
	})
	e.Args = []string{"a\nb", "</script>"}
	e.Gaps = []ledger.Gap{ledger.GapTruncated, ledger.GapParentMissing}
	got := apitypes.FromEntry(e)
	if got.ID != string(e.ID) || !got.At.Equal(at) || got.Node != "test-node" ||
		got.Kind != apitypes.KindKprobe || got.Severity != apitypes.SeverityCritical || got.Hook != "tcp_connect" ||
		got.Policy != "net" || got.Action != "sigkill" {
		t.Fatalf("FromEntry scalars = %+v", got)
	}
	if strings.Join(got.Args, "|") != "a\nb|</script>" || len(got.Tags) != 1 ||
		len(got.Gaps) != 2 || got.Gaps[1] != apitypes.GapParentMissing {
		t.Fatalf("FromEntry arrays = %q %q %q", got.Args, got.Tags, got.Gaps)
	}
	p := got.Process
	if p.ExecID != "exec-1" || p.ParentExecID != "exec-0" || p.PID != 42 ||
		p.Binary != "/usr/bin/curl" || p.Args != "-s http://x" || p.ContainerID != "c1" {
		t.Fatalf("FromEntry process = %+v", p)
	}
}

func TestFromProcessNullExit(t *testing.T) {
	p := ledger.Process{ExecID: "exec-1", Started: at}
	if got := fields(t, apitypes.FromProcess(p)); got["exited"] != "null" {
		t.Fatalf("exited = %s, want null", got["exited"])
	}
	if got := apitypes.FromProcess(p); got.Started == nil || !got.Started.Equal(at) {
		t.Fatalf("started = %v, want %v", got.Started, at)
	}
	p.Exited, p.ExitSignal = at.Add(time.Second), "SIGKILL"
	got := apitypes.FromProcess(p)
	if got.Exited == nil || !got.Exited.Equal(p.Exited) || got.ExitSignal != "SIGKILL" {
		t.Fatalf("exited = %v, signal %q", got.Exited, got.ExitSignal)
	}
}

func TestFromProcessNullStart(t *testing.T) {
	if got := fields(t, apitypes.FromProcess(ledger.Process{})); got["started"] != "null" {
		t.Fatalf("started = %s, want null for an unknown start", got["started"])
	}
}

func TestFromTreeSaysWhetherItWasTruncated(t *testing.T) {
	for _, truncated := range []bool{false, true} {
		got := fields(t, apitypes.FromTree(ledger.Tree{Truncated: truncated}))
		if want := fmt.Sprint(truncated); got["truncated"] != want {
			t.Errorf("truncated = %s, want %s", got["truncated"], want)
		}
	}
}

func TestFromDetailAndTreeUseEmptyArrays(t *testing.T) {
	if got := fields(t, apitypes.FromDetail(ledger.Detail{})); got["lineage"] != "[]" {
		t.Errorf("lineage = %s, want []", got["lineage"])
	}
	if got := fields(t, apitypes.FromTree(ledger.Tree{})); got["roots"] != "[]" {
		t.Errorf("roots = %s, want []", got["roots"])
	}
	tree := apitypes.FromTree(ledger.Tree{Roots: []ledger.TreeNode{{Process: ledger.Process{ProcessRef: ledger.ProcessRef{ExecID: "a"}}}}})
	if got := fields(t, tree.Roots[0]); got["children"] != "[]" {
		t.Errorf("children = %s, want []", got["children"])
	}
	page := fields(t, apitypes.FromPage(ledger.Page{}))
	if page["entries"] != "[]" || page["next"] != "null" {
		t.Errorf("empty page = %v, want entries [] and next null", page)
	}
}

func TestToQueryRejectsValuesOutsideTheContract(t *testing.T) {
	kind := []apitypes.Kind{apitypes.KindExec, "bogus"}
	sev := apitypes.Severity("extreme")
	zero, tooMany := 0, ledger.MaxLimit+1
	bad := "!!!"
	for name, p := range map[string]apitypes.ListEntriesParams{
		"kind":         {Kind: &kind},
		"min_severity": {MinSeverity: &sev},
		"limit 0":      {Limit: &zero},
		"limit max+1":  {Limit: &tooMany},
		"before":       {Before: &bad},
	} {
		if _, err := apitypes.ToQuery(p); !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("%s: error = %v, want errs.ErrInvalid", name, err)
		}
	}
}
