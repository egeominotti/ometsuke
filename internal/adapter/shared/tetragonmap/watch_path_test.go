package tetragonmap

import (
	"testing"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestFileWatchRequiresAResolvedTypedFileArgument(t *testing.T) {
	for _, tc := range []struct {
		name, arg string
		exact     bool
	}{
		{"file", `{"file_arg":{"path":"/etc/shadow"}}`, true},
		{"path or mount-relative dentry", `{"path_arg":{"path":"/etc/shadow"}}`, false},
		{"unresolved file", `{"file_arg":{"path":"/etc/shadow","flags":"unresolvedPathComponents"}}`, false},
		{"unresolved path", `{"path_arg":{"path":"/etc/shadow","flags":"unresolvedPathComponents"}}`, false},
		{"a string resembling a protected file", `{"string_arg":"/etc/shadow"}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			line := `{"process_kprobe":{"process":{"exec_id":"observed","binary":"/bin/helper"},"function_name":"security_file_open","args":[` + tc.arg + `]},"node_name":"test-host","time":"2026-06-01T10:00:00Z"}`
			e, err := Entry(parse(t, []byte(line)))
			if err != nil {
				t.Fatal(err)
			}
			if len(e.Args) != 1 || e.Args[0] != "/etc/shadow" {
				t.Fatal("displayed argument changed")
			}
			_, target := ledger.WatchTarget(e)
			if (target == "/etc/shadow") != tc.exact || (len(ledger.ThreatSignals([]ledger.Entry{e})) == 1) != tc.exact {
				t.Fatal("exact watch provenance is incorrect")
			}
		})
	}
}
