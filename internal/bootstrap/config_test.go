package bootstrap

import (
	"errors"
	"flag"
	"io/fs"
	"strings"
	"testing"
)

func TestValidateListen(t *testing.T) {
	tests := []struct {
		addr string
		ok   bool
	}{
		{"127.0.0.1:7070", true},
		{"[::1]:7070", true},
		{"localhost:7070", true},
		{"127.0.0.1:0", true},
		{"0.0.0.0:7070", false},
		{":7070", false},
		{"192.168.1.5:7070", false},
		{"nonsense", false},
	}
	for _, tt := range tests {
		t.Run(tt.addr, func(t *testing.T) {
			err := ValidateListen(tt.addr)
			if tt.ok && err != nil {
				t.Fatalf("ValidateListen(%q) = %v, want nil", tt.addr, err)
			}
			if !tt.ok && err == nil {
				t.Fatalf("ValidateListen(%q) = nil, want an error", tt.addr)
			}
			if !tt.ok && !strings.Contains(err.Error(), "loopback") {
				t.Fatalf("error %q does not name loopback", err)
			}
		})
	}
}

func envOf(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

// fakeFile is one entry of a fake file system.
type fakeFile struct {
	mode fs.FileMode
	data string
}

// filesOf is a FileReader on a fake file system: a missing path is
// fs.ErrNotExist, and only a regular file has content.
func filesOf(m map[string]fakeFile) FileReader {
	return func(path string) (fs.FileMode, []byte, error) {
		f, ok := m[path]
		if !ok {
			return 0, nil, &fs.PathError{Op: "stat", Path: path, Err: fs.ErrNotExist}
		}
		if !f.mode.IsRegular() {
			return f.mode, nil, nil
		}
		return f.mode, []byte(f.data), nil
	}
}

func account() string { return "alice" }

// parse is ParseConfig on an empty file system and the account "alice".
func parse(args []string, env map[string]string) (Config, error) {
	return ParseConfig(args, envOf(env), filesOf(nil), account)
}

// withDefaults is cfg with every default this test file does not set.
func withDefaults(cfg Config) Config {
	cfg.Docker = "unix:///var/run/docker.sock"
	cfg.Operator = "alice"
	cfg.TypesafeURL = "https://api.typesafe.ai"
	cfg.LiquidURL = "https://api.liquid.ai"
	cfg.LLM = ModelConfig{Provider: "anthropic", BaseURL: "https://api.anthropic.com", Model: "claude-opus-5-5", Format: "schema"}
	cfg.BudgetMicros = 1_000_000
	cfg.WhenBudgetOut = "person"
	return cfg
}

func TestParseConfigPrecedence(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		cfg, err := parse([]string{"-replay", "r.jsonl"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		want := withDefaults(Config{Listen: "127.0.0.1:7070", DataDir: "./ometsuke-data", Replay: "r.jsonl", PoliciesDir: "ometsuke-data/policies"})
		if cfg != want {
			t.Fatalf("cfg = %+v, want %+v", cfg, want)
		}
	})
	t.Run("environment beats the default", func(t *testing.T) {
		env := map[string]string{
			"OMETSUKE_LISTEN":       "127.0.0.1:9000",
			"OMETSUKE_DATA":         "/env/data",
			"OMETSUKE_REPLAY":       "/env/replay.jsonl",
			"OMETSUKE_REPLAY_SPEED": "2.5",
		}
		cfg, err := parse(nil, env)
		if err != nil {
			t.Fatal(err)
		}
		want := withDefaults(Config{Listen: "127.0.0.1:9000", DataDir: "/env/data", Replay: "/env/replay.jsonl", ReplaySpeed: 2.5, PoliciesDir: "/env/data/policies"})
		if cfg != want {
			t.Fatalf("cfg = %+v, want %+v", cfg, want)
		}
	})
	t.Run("flag beats the environment", func(t *testing.T) {
		env := map[string]string{
			"OMETSUKE_LISTEN":       "127.0.0.1:9000",
			"OMETSUKE_DATA":         "/env/data",
			"OMETSUKE_REPLAY":       "/env/replay.jsonl",
			"OMETSUKE_REPLAY_SPEED": "2.5",
		}
		args := []string{"-listen", "[::1]:8000", "-data", "/flag/data", "-replay", "/flag/r.jsonl", "-replay-speed", "10"}
		cfg, err := parse(args, env)
		if err != nil {
			t.Fatal(err)
		}
		want := withDefaults(Config{Listen: "[::1]:8000", DataDir: "/flag/data", Replay: "/flag/r.jsonl", ReplaySpeed: 10, PoliciesDir: "/flag/data/policies"})
		if cfg != want {
			t.Fatalf("cfg = %+v, want %+v", cfg, want)
		}
	})
}

func TestParseConfigErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
		env  map[string]string
		want string
	}{
		{"non-loopback", []string{"-replay", "r", "-listen", "0.0.0.0:7070"}, nil, "loopback"},
		{"non-loopback from env", []string{"-replay", "r"}, map[string]string{"OMETSUKE_LISTEN": ":7070"}, "loopback"},
		{"bad speed in env", []string{"-replay", "r"}, map[string]string{"OMETSUKE_REPLAY_SPEED": "fast"}, "OMETSUKE_REPLAY_SPEED"},
		{"negative speed", []string{"-replay", "r", "-replay-speed", "-1"}, nil, "replay-speed"},
		{"unknown flag", []string{"-nope"}, nil, "nope"},
		{"positional argument", []string{"-replay", "r", "extra"}, nil, "unexpected argument (not shown)"},
		{"positional setting", []string{"ANTHROPIC_API_KEY=" + fakeKey}, nil, "unexpected argument ANTHROPIC_API_KEY=…"},
		{"mistyped flag", []string{"-tetragn", "x"}, nil, "-tetragn"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parse(tt.args, tt.env)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

func TestParseConfigErrorsShowNoValue(t *testing.T) {
	for _, args := range [][]string{
		{"extra" + fakeKey},
		{"ANTHROPIC_API_KEY=" + fakeKey},
		{fakeKey + "abcDEF=="},
		{"-replay-speed=" + fakeKey},
		{"-replay-speed", fakeKey},
		{"-mcp=" + fakeKey},
		{"-version=" + fakeKey},
		{"-" + fakeKey + "ABC"},
		{"--" + fakeKey + "ABC=x"},
		{"---" + fakeKey},
		{"-=" + fakeKey},
	} {
		_, err := parse(args, nil)
		if err == nil {
			t.Errorf("ParseConfig(%q) = nil, want an error", args)
			continue
		}
		if strings.Contains(err.Error(), fakeKey) || strings.Contains(err.Error(), "0123456789") {
			t.Errorf("ParseConfig(%q) shows the value: %v", args, err)
		}
	}
	for _, args := range [][]string{{"-mcp=false"}, {"-mcp=1"}, {"-mcp"}} {
		if _, err := parse(args, nil); err != nil {
			t.Errorf("ParseConfig(%q) = %v", args, err)
		}
	}
	if _, err := parse([]string{"-replay-speed=fast"}, nil); err == nil || !strings.Contains(err.Error(), "-replay-speed") {
		t.Errorf("a bad speed flag: %v, want it named", err)
	}
	if _, err := parse([]string{"-mcp=maybe"}, nil); err == nil || !strings.Contains(err.Error(), "-mcp") {
		t.Errorf("a bad -mcp: %v, want it named", err)
	}
}

func TestParseConfigHelpReturnsTheUsage(t *testing.T) {
	_, err := parse([]string{"-h"}, nil)
	if !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("err = %v, want flag.ErrHelp", err)
	}
	for _, name := range []string{"-listen", "-version", "-tetragon", "-tetragon-metrics", "-tetragon-filter", "-docker", "-policies", "-graphs", "-operator", "-mcp", "-config"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("help text does not list %s:\n%s", name, err)
		}
	}
	if n := strings.Count(err.Error(), "exclude each other, from any source"); n != 2 {
		t.Errorf("help says %d times that -tetragon and -replay exclude each other, want 2:\n%s", n, err)
	}
	if strings.Contains(err.Error(), "help requested") {
		t.Fatalf("help text %q carries the flag package's error", err)
	}
}

func TestNoFlagCarriesASecret(t *testing.T) {
	fs := newFlagSet(&strings.Builder{})
	fs.VisitAll(func(f *flag.Flag) {
		for _, word := range []string{"key", "secret", "token", "password", "typesafe", "liquid", "anthropic"} {
			if strings.Contains(strings.ToLower(f.Name+" "+f.Usage), word) {
				t.Errorf("flag -%s mentions %q", f.Name, word)
			}
		}
	})
}

func TestParseConfigReadsTheSpeedFromTheEnvironmentOnlyWithoutTheFlag(t *testing.T) {
	cfg, err := parse([]string{"-replay", "r", "-replay-speed", "2"}, map[string]string{"OMETSUKE_REPLAY_SPEED": "fast"})
	if err != nil || cfg.ReplaySpeed != 2 {
		t.Fatalf("cfg = %+v, %v; want speed 2 and the environment unread", cfg, err)
	}
}

func TestParseConfigVersion(t *testing.T) {
	broken := map[string]string{"OMETSUKE_REPLAY_SPEED": "fast", "OMETSUKE_CONFIG": "/missing.env"}
	for _, args := range [][]string{{"-version"}, {"-version=true"}, {"--version"}} {
		cfg, err := parse(args, broken)
		if err != nil || !cfg.Version {
			t.Errorf("ParseConfig(%q) = %+v, %v; want Version and no error", args, cfg, err)
		}
	}
	if cfg, err := parse([]string{"-version=false", "-replay", "r"}, nil); err != nil || cfg.Version {
		t.Errorf("-version=false gave %+v, %v", cfg, err)
	}
}
