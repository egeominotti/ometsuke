// Package bootstrap is the composition root: it reads the configuration and
// wires every adapter and use case into the running server.
package bootstrap

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Defaults of the configuration.
const (
	defaultListen   = "127.0.0.1:7070"
	defaultDataDir  = "./ometsuke-data"
	defaultDocker   = "unix:///var/run/docker.sock"
	defaultTypesafe = "https://api.typesafe.ai"
	defaultLiquid   = "https://api.liquid.ai"
	defaultBudget   = "1.00"
	defaultWhenOut  = "person"
)

// Config is what the process is started with.
type Config struct {
	// Listen is the loopback address the HTTP API serves on.
	Listen string
	// DataDir holds the SQLite database; it is created if missing.
	DataDir string
	// Replay is the recording of Tetragon JSON events to ingest. It excludes
	// Tetragon; with neither, the console opens on first run.
	Replay string
	// Demo selects synthetic firewall history and disables the kernel adapter.
	Demo bool
	// DevelopmentTelegramLoopback points the dev lab at its local Bot API simulator.
	DevelopmentTelegramLoopback string
	// ReplaySpeed scales the recorded gaps by 1/ReplaySpeed; 0 means as fast
	// as possible.
	ReplaySpeed float64
	// Version asks for the version instead of a server; when it is set,
	// nothing else is read or checked.
	Version bool
	// BuildVersion identifies the running release to agent clients.
	BuildVersion string

	// Tetragon is the live agent's socket, unix:// and an absolute path.
	Tetragon string
	// TetragonMetrics is Tetragon's metrics URL, http on a loopback host; empty
	// when its metrics server is not known.
	TetragonMetrics string
	// TetragonFilter is passed to Tetragon's GetEvents unchanged.
	TetragonFilter string
	// Docker is the Docker socket, unix:// and an absolute path, or "off".
	Docker string
	// PoliciesDir keeps Ometsuke's copies of the policies it loaded; it is
	// <DataDir>/policies by default. ParseConfig only checks it; the policy
	// store creates it.
	PoliciesDir string
	// GraphsDir holds decision graphs besides the built-in one; empty means
	// the built-in graph only.
	GraphsDir string
	// Operator is the name every seal is recorded under; by default, the
	// account that runs Ometsuke.
	Operator string
	// PrivateOperatorLink writes the per-run operator URL to the private data directory.
	PrivateOperatorLink bool
	// ConfigFile is the KEY=VALUE file that was read, if any.
	ConfigFile string
	// MCP serves the agent interface on /mcp of the same listener.
	MCP bool

	// Judge is "", "jev" or "liquid".
	Judge string
	// Judge credentials and base URLs.
	TypesafeKey, LiquidKey Secret
	TypesafeURL, LiquidURL string
	// LLM selects the protocol, model and endpoint used for explanations.
	LLM ModelConfig
	// BudgetMicros is the daily spending limit in millionths of a US dollar.
	BudgetMicros int64
	// WhenBudgetOut is "person" (a person decides) or "record" (the entry is
	// only recorded) once the day's budget is spent.
	WhenBudgetOut string

	// Auth holds optional OIDC/token authentication, RBAC and TLS settings.
	Auth AuthConfig
	// FleetNodeToken authenticates multi-host node agents connecting to the hub.
	FleetNodeToken Secret
	// Enterprise holds optional DFIR scheduling, CRI, retention, Prometheus metrics and signing settings.
	Enterprise EnterpriseConfig

	// A missing startup key can be overridden only by a committed dashboard
	// configuration. The provider journal makes the final decision under lock.
	missingProviderKey string
}

// FileReader returns a file's mode and, for a regular file only, its content.
// A missing file is an error matching fs.ErrNotExist. ReadLocalFile is the
// one main passes.
type FileReader func(path string) (fs.FileMode, []byte, error)

// ParseConfig reads the configuration from args (without the program name),
// the environment and the config file named by -config or OMETSUKE_CONFIG. A
// flag wins over the environment, the environment over the file, and the file
// over the default; a setting is not read from a source that a stronger one
// already set. Secrets have no flag. account names the default operator.
// Positional arguments are an error. Asking for help returns an error
// matching flag.ErrHelp whose text is the usage. ParseConfig changes nothing
// on disk.
func ParseConfig(args []string, getenv func(string) string, read FileReader, account func() string) (Config, error) {
	var usage bytes.Buffer
	fs := newFlagSet(&usage)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return Config{}, helpError{usage: usage.String()}
		}
		return Config{}, flagError(err)
	}
	if fs.NArg() > 0 {
		return Config{}, unexpectedArgument(fs.Arg(0))
	}
	if v, name, ok := (sources{flags: fs}).get("version", ""); ok {
		version, err := strconv.ParseBool(v)
		if err != nil {
			return Config{}, fmt.Errorf("%s must be true or false", name)
		}
		if version {
			return Config{Version: true}, nil
		}
	}
	src := sources{flags: fs, getenv: getenv}
	if path, _, ok := src.get("config", "OMETSUKE_CONFIG"); ok && path != "" {
		file, err := readConfigFile(path, read)
		if err != nil {
			return Config{}, err
		}
		src.file, src.path = file, path
	}
	return src.resolve(read, account)
}

// newFlagSet defines every flag. The values are read back through sources,
// so the defaults here are only what -h shows. Every flag takes any text and
// is checked afterwards, because the flag package quotes a value it refuses.
func newFlagSet(usage io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet("ometsuke", flag.ContinueOnError)
	fs.SetOutput(usage)
	fs.String("listen", defaultListen, "loopback `address` to serve the API and the console on (OMETSUKE_LISTEN)")
	fs.String("data", defaultDataDir, "`directory` for the database (OMETSUKE_DATA)")
	fs.String("tetragon", "", "live Tetragon agent, unix:// and an absolute `path`; -tetragon and -replay exclude each other, from any source (OMETSUKE_TETRAGON)")
	fs.String("replay", "", "`recording` of Tetragon events to ingest; -tetragon and -replay exclude each other, from any source (OMETSUKE_REPLAY)")
	fs.String("replay-speed", "", "replay speed `factor`, 0 for as fast as possible (OMETSUKE_REPLAY_SPEED)")
	fs.String("tetragon-metrics", "", "Tetragon's metrics `URL`, http on a loopback host (OMETSUKE_TETRAGON_METRICS)")
	fs.String("tetragon-filter", "", "event `filter` passed to Tetragon unchanged, at most 1,024 characters (OMETSUKE_TETRAGON_FILTER)")
	fs.String("docker", defaultDocker, "Docker `socket`, unix:// and an absolute path, or off (OMETSUKE_DOCKER)")
	fs.String("policies", "", "`directory` for the kept copies of policies (default <data>/policies) (OMETSUKE_POLICIES)")
	fs.String("graphs", "", "`directory` of decision graphs besides the built-in one (OMETSUKE_GRAPHS)")
	fs.String("operator", "", "`name` seals are recorded under (default the account that runs Ometsuke) (OMETSUKE_OPERATOR)")
	fs.String("operator-link", "stderr", "operator link destination, stderr or file in the private data directory (OMETSUKE_OPERATOR_LINK)")
	fs.Var(&switchFlag{}, "mcp", "serve the read-only agent interface on /mcp (OMETSUKE_MCP)")
	fs.String("config", "", "`file` of NAME=VALUE settings and credentials, mode 0600 (OMETSUKE_CONFIG)")
	fs.Var(&switchFlag{}, "version", "print the version and exit")
	registerAuthFlags(fs)
	registerEnterpriseFlags(fs)
	return fs
}

// switchFlag is a boolean flag that takes any text, checked afterwards: -name
// alone sets it to "true".
type switchFlag struct{ v string }

func (f *switchFlag) String() string     { return f.v }
func (f *switchFlag) Set(v string) error { f.v = v; return nil }
func (f *switchFlag) IsBoolFlag() bool   { return true }

// sources is where a setting can come from, strongest first.
type sources struct {
	flags  *flag.FlagSet
	getenv func(string) string
	file   map[string]string // the config file's settings, nil without one
	path   string            // the config file's path
}

// get returns a setting and its name for an error: "-flag" when args gave the
// flag, the variable when the environment set it, "KEY in path" when the
// config file did. An empty variable or file value is not set; an empty flag
// is. flagName is "" for a setting without a flag.
func (s sources) get(flagName, key string) (value, name string, ok bool) {
	if flagName != "" && flagGiven(s.flags, flagName) {
		return s.flags.Lookup(flagName).Value.String(), "-" + flagName, true
	}
	if key == "" {
		return "", "-" + flagName, false
	}
	if v := s.getenv(key); v != "" {
		return v, key, true
	}
	if v := s.file[key]; v != "" {
		return v, key + " in " + s.path, true
	}
	if flagName != "" {
		return "", "-" + flagName, false
	}
	return "", key, false
}

// str is get with a default for a setting that is not set.
func (s sources) str(flagName, key, def string) (value, name string) {
	v, name, ok := s.get(flagName, key)
	if !ok {
		return def, name
	}
	return v, name
}

// secret reads a credential, which has no flag. A value with a space or a
// control character is refused, naming the setting and never the value: it
// is a paste gone wrong, and sent as it is it would fail far from here.
func (s sources) secret(key string) (Secret, error) {
	v, name, ok := s.get("", key)
	if !ok {
		return Secret{}, nil
	}
	if !utf8.ValidString(v) || strings.ContainsFunc(v, func(r rune) bool { return unicode.IsSpace(r) || !unicode.IsPrint(r) }) {
		return Secret{}, fmt.Errorf("%s must not contain spaces or control characters", name)
	}
	if name == key {
		return newSecret(v, "the environment ("+key+")"), nil
	}
	return newSecret(v, "the config file "+s.path), nil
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
	if isLoopbackHost(host) {
		return nil
	}
	return fmt.Errorf("listen address %q is not loopback: use 127.0.0.1, ::1 or localhost", addr)
}

// isLoopbackHost reports whether host is localhost or a loopback IP.
func isLoopbackHost(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
