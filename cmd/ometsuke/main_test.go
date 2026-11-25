package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunWithoutServing(t *testing.T) {
	for _, tc := range []struct {
		name         string
		args         []string
		code         int
		stdout       string
		stderrHas    string
		stderrHasNot string
	}{
		{"help", []string{"-h"}, 0, "", "-version", "help requested"},
		{"version", []string{"-version"}, 0, "ometsuke dev\n", "", ""},
		{"version=true", []string{"-version=true"}, 0, "ometsuke dev\n", "", ""},
		{"positional argument", []string{"-replay", "r.jsonl", "extra"}, 2, "", "extra", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tc.args, func(string) string { return "" }, &stdout, &stderr)
			if code != tc.code {
				t.Errorf("exit status = %d, want %d; stderr %q", code, tc.code, stderr.String())
			}
			if stdout.String() != tc.stdout {
				t.Errorf("stdout = %q, want %q", stdout.String(), tc.stdout)
			}
			if !strings.Contains(stderr.String(), tc.stderrHas) {
				t.Errorf("stderr %q does not contain %q", stderr.String(), tc.stderrHas)
			}
			if tc.stderrHasNot != "" && strings.Contains(stderr.String(), tc.stderrHasNot) {
				t.Errorf("stderr %q contains %q", stderr.String(), tc.stderrHasNot)
			}
		})
	}
}
