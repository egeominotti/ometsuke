// Package bootstrap is the composition root: it reads the configuration and
// wires every adapter and use case into the running server.
package bootstrap

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"math"
	"net"
	"strconv"
)

// Defaults of the configuration.
const (
	defaultListen  = "127.0.0.1:7070"
	defaultDataDir = "./ometsuke-data"
)

// Config is what the process is started with.
type Config struct {
	// Listen is the loopback address the HTTP API serves on.
	Listen string
	// DataDir holds the SQLite database; it is created if missing.
	DataDir string
	// Replay is the recording of Tetragon JSON events to ingest.
	Replay string
	// ReplaySpeed scales the recorded gaps by 1/ReplaySpeed; 0 means as fast
	// as possible.
	ReplaySpeed float64
	// Version asks for the version instead of a server; when it is set,
	// nothing else is read or checked.
	Version bool
}

// ParseConfig reads the configuration from args (without the program name)
// and the environment. A flag wins over the environment, and the environment
// over the default; OMETSUKE_REPLAY_SPEED is not read at all when
// -replay-speed is given. Positional arguments are an error. Asking for help
// returns an error matching flag.ErrHelp whose text is the usage.
func ParseConfig(args []string, getenv func(string) string) (Config, error) {
	env := func(name, def string) string {
		if v := getenv(name); v != "" {
			return v
		}
		return def
	}
	var cfg Config
	var usage bytes.Buffer
	fs := flag.NewFlagSet("ometsuke", flag.ContinueOnError)
	fs.SetOutput(&usage)
	fs.StringVar(&cfg.Listen, "listen", env("OMETSUKE_LISTEN", defaultListen), "loopback `address` to serve the API and the console on (OMETSUKE_LISTEN)")
	fs.StringVar(&cfg.DataDir, "data", env("OMETSUKE_DATA", defaultDataDir), "`directory` for the database (OMETSUKE_DATA)")
	fs.StringVar(&cfg.Replay, "replay", getenv("OMETSUKE_REPLAY"), "recording of Tetragon events to ingest, required (OMETSUKE_REPLAY)")
	fs.Float64Var(&cfg.ReplaySpeed, "replay-speed", 0, "replay speed factor, 0 for as fast as possible (OMETSUKE_REPLAY_SPEED)")
	fs.BoolVar(&cfg.Version, "version", false, "print the version and exit")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return Config{}, helpError{usage: usage.String()}
		}
		return Config{}, err
	}
	if fs.NArg() > 0 {
		return Config{}, fmt.Errorf("unexpected argument %q: ometsuke takes only flags", fs.Arg(0))
	}
	if cfg.Version {
		return Config{Version: true}, nil
	}
	if !flagGiven(fs, "replay-speed") {
		if v := getenv("OMETSUKE_REPLAY_SPEED"); v != "" {
			speed, err := strconv.ParseFloat(v, 64)
			if err != nil {
				return Config{}, fmt.Errorf("OMETSUKE_REPLAY_SPEED: %w", err)
			}
			cfg.ReplaySpeed = speed
		}
	}
	if cfg.Replay == "" {
		return Config{}, errors.New("-replay is required until the Tetragon source lands")
	}
	if !(cfg.ReplaySpeed >= 0) || math.IsInf(cfg.ReplaySpeed, 0) {
		return Config{}, fmt.Errorf("-replay-speed must be 0 or a positive number, got %v", cfg.ReplaySpeed)
	}
	if err := ValidateListen(cfg.Listen); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// helpError is what ParseConfig returns for -h: its text is the usage, and
// it matches flag.ErrHelp.
type helpError struct{ usage string }

func (e helpError) Error() string { return e.usage }
func (e helpError) Unwrap() error { return flag.ErrHelp }

// flagGiven reports whether args set the named flag.
func flagGiven(fs *flag.FlagSet, name string) bool {
	given := false
	fs.Visit(func(f *flag.Flag) { given = given || f.Name == name })
	return given
}

// ValidateListen accepts only a loopback host: localhost, 127.0.0.0/8 or ::1.
// Tetragon's API has no authentication, so nothing here may face the network.
func ValidateListen(addr string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("listen address %q must be a loopback host:port: %w", addr, err)
	}
	if host == "localhost" {
		return nil
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return nil
	}
	return fmt.Errorf("listen address %q is not loopback: use 127.0.0.1, ::1 or localhost", addr)
}
