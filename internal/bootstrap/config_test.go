package bootstrap

import (
	"errors"
	"flag"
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

func TestParseConfigPrecedence(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		cfg, err := ParseConfig([]string{"-replay", "r.jsonl"}, envOf(nil))
		if err != nil {
			t.Fatal(err)
		}
		want := Config{Listen: "127.0.0.1:7070", DataDir: "./ometsuke-data", Replay: "r.jsonl"}
		if cfg != want {
			t.Fatalf("cfg = %+v, want %+v", cfg, want)
		}
	})
	t.Run("environment beats the default", func(t *testing.T) {
		env := envOf(map[string]string{
			"OMETSUKE_LISTEN":       "127.0.0.1:9000",
			"OMETSUKE_DATA":         "/env/data",
			"OMETSUKE_REPLAY":       "/env/replay.jsonl",
			"OMETSUKE_REPLAY_SPEED": "2.5",
		})
		cfg, err := ParseConfig(nil, env)
		if err != nil {
			t.Fatal(err)
		}
		want := Config{Listen: "127.0.0.1:9000", DataDir: "/env/data", Replay: "/env/replay.jsonl", ReplaySpeed: 2.5}
		if cfg != want {
			t.Fatalf("cfg = %+v, want %+v", cfg, want)
		}
	})
	t.Run("flag beats the environment", func(t *testing.T) {
		env := envOf(map[string]string{
			"OMETSUKE_LISTEN":       "127.0.0.1:9000",
			"OMETSUKE_DATA":         "/env/data",
			"OMETSUKE_REPLAY":       "/env/replay.jsonl",
			"OMETSUKE_REPLAY_SPEED": "2.5",
		})
		args := []string{"-listen", "[::1]:8000", "-data", "/flag/data", "-replay", "/flag/r.jsonl", "-replay-speed", "10"}
		cfg, err := ParseConfig(args, env)
		if err != nil {
			t.Fatal(err)
		}
		want := Config{Listen: "[::1]:8000", DataDir: "/flag/data", Replay: "/flag/r.jsonl", ReplaySpeed: 10}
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
		{"missing replay", nil, nil, "-replay is required until the Tetragon source lands"},
		{"non-loopback", []string{"-replay", "r", "-listen", "0.0.0.0:7070"}, nil, "loopback"},
		{"non-loopback from env", []string{"-replay", "r"}, map[string]string{"OMETSUKE_LISTEN": ":7070"}, "loopback"},
		{"bad speed in env", []string{"-replay", "r"}, map[string]string{"OMETSUKE_REPLAY_SPEED": "fast"}, "OMETSUKE_REPLAY_SPEED"},
		{"negative speed", []string{"-replay", "r", "-replay-speed", "-1"}, nil, "replay-speed"},
		{"unknown flag", []string{"-nope"}, nil, "nope"},
		{"positional argument", []string{"-replay", "r", "extra"}, nil, `"extra"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseConfig(tt.args, envOf(tt.env))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

func TestParseConfigHelpReturnsTheUsage(t *testing.T) {
	_, err := ParseConfig([]string{"-h"}, envOf(nil))
	if !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("err = %v, want flag.ErrHelp", err)
	}
	if !strings.Contains(err.Error(), "-listen") || !strings.Contains(err.Error(), "-version") {
		t.Fatalf("help text %q does not list the flags", err)
	}
	if strings.Contains(err.Error(), "help requested") {
		t.Fatalf("help text %q carries the flag package's error", err)
	}
}

func TestParseConfigReadsTheSpeedFromTheEnvironmentOnlyWithoutTheFlag(t *testing.T) {
	env := envOf(map[string]string{"OMETSUKE_REPLAY_SPEED": "fast"})
	cfg, err := ParseConfig([]string{"-replay", "r", "-replay-speed", "2"}, env)
	if err != nil || cfg.ReplaySpeed != 2 {
		t.Fatalf("cfg = %+v, %v; want speed 2 and the environment unread", cfg, err)
	}
}

func TestParseConfigVersion(t *testing.T) {
	for _, args := range [][]string{{"-version"}, {"-version=true"}, {"--version"}} {
		cfg, err := ParseConfig(args, envOf(map[string]string{"OMETSUKE_REPLAY_SPEED": "fast"}))
		if err != nil || !cfg.Version {
			t.Errorf("ParseConfig(%q) = %+v, %v; want Version and no error", args, cfg, err)
		}
	}
	if cfg, err := ParseConfig([]string{"-version=false", "-replay", "r"}, envOf(nil)); err != nil || cfg.Version {
		t.Errorf("-version=false gave %+v, %v", cfg, err)
	}
}
