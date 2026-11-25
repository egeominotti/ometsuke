package main

import (
	"bytes"
	"io/fs"
	"strings"
	"testing"
)

// noFiles is a FileReader on an empty file system.
func noFiles(path string) (fs.FileMode, []byte, error) {
	return 0, nil, &fs.PathError{Op: "stat", Path: path, Err: fs.ErrNotExist}
}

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
		{"positional argument", []string{"-replay", "r.jsonl", "extra"}, 2, "", "unexpected argument (not shown)", "extra"},
		{"positional setting", []string{"ANTHROPIC_API_KEY=fake-key-0123"}, 2, "", "unexpected argument ANTHROPIC_API_KEY=…", "fake-key"},
		{"both sources", []string{"-tetragon", "unix:///x", "-replay", "y"}, 2, "", "ometsuke: give -tetragon or -replay, not both\n", ""},
		{"missing config file", []string{"-config", "/nowhere.env"}, 2, "", "/nowhere.env", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tc.args, func(string) string { return "" }, noFiles, func() string { return "alice" }, &stdout, &stderr)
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

func TestHelpListsTheSettingsAndNoSecretFlag(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-h"}, func(string) string { return "" }, noFiles, func() string { return "alice" }, &stdout, &stderr); code != 0 {
		t.Fatalf("exit status %d", code)
	}
	help := stderr.String()
	for _, flag := range []string{"-tetragon", "-policies", "-mcp", "-config"} {
		if !strings.Contains(help, "  "+flag+" ") && !strings.Contains(help, "  "+flag+"\n") {
			t.Errorf("help does not list %s:\n%s", flag, help)
		}
	}
	for _, secret := range []string{"TYPESAFE_API_KEY", "LIQUID_API_KEY", "ANTHROPIC_API_KEY", "-typesafe", "-liquid", "-anthropic", "-key", "-api-key"} {
		if strings.Contains(help, secret) {
			t.Errorf("help names %s:\n%s", secret, help)
		}
	}
}

func TestOperatorAccount(t *testing.T) {
	if got := operatorAccount(func() (string, error) { return "bob", nil }); got != "bob" {
		t.Errorf("account = %q, want bob", got)
	}
	for _, broken := range []func() (string, error){
		func() (string, error) { return "", nil },
		func() (string, error) { return "x", fs.ErrNotExist },
	} {
		if got := operatorAccount(broken); got != "Operator" {
			t.Errorf("account = %q, want the fallback Operator", got)
		}
	}
}
