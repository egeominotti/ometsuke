package bootstrap

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// Limits of the settings.
const (
	maxFilter        = 1024
	maxOperator      = 64
	maxBudgetDollars = 10_000
)

// resolve reads every setting from s and checks it. Errors name the setting
// as it was given and never print a value that could be a credential.
func (s sources) resolve(read FileReader, account func() string) (Config, error) {
	cfg := Config{ConfigFile: s.path}
	for _, step := range []func(*Config) error{
		s.resolveSources,
		func(cfg *Config) error { return s.resolveLocal(cfg, read, account) },
		s.resolveServices,
	} {
		if err := step(&cfg); err != nil {
			return Config{}, err
		}
	}
	if cfg.missingProviderKey != "" && !mayRestoreProviders(read, cfg.DataDir) {
		return Config{}, errors.New(cfg.missingProviderKey)
	}
	return cfg, nil
}

// resolveSources reads the listener, the data directory and the event
// sources: a live socket or a recording, or neither for first run.
func (s sources) resolveSources(cfg *Config) error {
	cfg.Listen, _ = s.str("listen", "OMETSUKE_LISTEN", defaultListen)
	if err := ValidateListen(cfg.Listen); err != nil {
		return err
	}
	cfg.DataDir, _ = s.str("data", "OMETSUKE_DATA", defaultDataDir)
	cfg.Replay, _ = s.str("replay", "OMETSUKE_REPLAY", "")
	if v, name, ok := s.get("replay-speed", "OMETSUKE_REPLAY_SPEED"); ok {
		speed, err := strconv.ParseFloat(v, 64)
		if err != nil || !(speed >= 0) || math.IsInf(speed, 0) {
			return fmt.Errorf("%s must be 0 or a positive number", name)
		}
		cfg.ReplaySpeed = speed
	}
	tetragon, name := s.str("tetragon", "OMETSUKE_TETRAGON", "")
	if tetragon != "" && !isUnixSocket(tetragon) {
		return fmt.Errorf("%s must be unix:// followed by an absolute path, such as unix:///var/run/tetragon/tetragon.sock", name)
	}
	if tetragon != "" && cfg.Replay != "" {
		return errors.New("give -tetragon or -replay, not both")
	}
	cfg.Tetragon = tetragon
	metrics, name := s.str("tetragon-metrics", "OMETSUKE_TETRAGON_METRICS", "")
	if metrics != "" && !isLoopbackHTTP(metrics) {
		return fmt.Errorf("%s must be an http URL on a loopback host, without a user, a query or a fragment, such as http://127.0.0.1:2112/metrics", name)
	}
	cfg.TetragonMetrics = metrics
	filter, name := s.str("tetragon-filter", "OMETSUKE_TETRAGON_FILTER", "")
	if utf8.RuneCountInString(filter) > maxFilter {
		return fmt.Errorf("%s is longer than 1,024 characters", name)
	}
	cfg.TetragonFilter = filter
	docker, name := s.str("docker", "OMETSUKE_DOCKER", defaultDocker)
	if docker != "off" && !isUnixSocket(docker) {
		return fmt.Errorf("%s must be off, or unix:// followed by an absolute path, such as %s", name, defaultDocker)
	}
	cfg.Docker = docker
	return nil
}

// resolveLocal reads the directories, the operator and the agent interface.
func (s sources) resolveLocal(cfg *Config, read FileReader, account func() string) error {
	policies, name := s.str("policies", "OMETSUKE_POLICIES", filepath.Join(cfg.DataDir, "policies"))
	if err := checkDir(read, policies, name, false); err != nil {
		return err
	}
	cfg.PoliciesDir = policies
	if graphs, name, ok := s.get("graphs", "OMETSUKE_GRAPHS"); ok && graphs != "" {
		if err := checkDir(read, graphs, name, true); err != nil {
			return err
		}
		cfg.GraphsDir = graphs
	}
	operator, name, ok := s.get("operator", "OMETSUKE_OPERATOR")
	if !ok {
		if operator = account(); !isOperatorName(operator) {
			return errors.New("the account that runs Ometsuke has no name usable as the operator's: give -operator, 1 to 64 printable characters")
		}
	}
	if !isOperatorName(operator) {
		return fmt.Errorf("%s must be 1 to 64 printable characters", name)
	}
	cfg.Operator = operator
	destination, name := s.str("operator-link", "OMETSUKE_OPERATOR_LINK", "stderr")
	switch destination {
	case "file":
		cfg.PrivateOperatorLink = true
	case "stderr":
	default:
		return fmt.Errorf("%s must be stderr or file", name)
	}
	if v, name, ok := s.get("mcp", "OMETSUKE_MCP"); ok {
		// The flag takes what strconv.ParseBool does; the environment and the
		// file take only these four.
		on, err := strconv.ParseBool(v)
		if err != nil || name != "-mcp" && !slices.Contains([]string{"1", "true", "0", "false"}, v) {
			return fmt.Errorf("%s must be 1, true, 0 or false", name)
		}
		cfg.MCP = on
	}
	return nil
}

// resolveServices reads the credentials, the judge, the services' addresses,
// the language model and the budget.
func (s sources) resolveServices(cfg *Config) error {
	for _, k := range []struct {
		dst *Secret
		key string
	}{
		{&cfg.TypesafeKey, "TYPESAFE_API_KEY"},
		{&cfg.LiquidKey, "LIQUID_API_KEY"},
	} {
		secret, err := s.secret(k.key)
		if err != nil {
			return err
		}
		*k.dst = secret
	}
	keys := map[string]Secret{"jev": cfg.TypesafeKey, "liquid": cfg.LiquidKey}
	keyNames := map[string]string{"jev": "TYPESAFE_API_KEY", "liquid": "LIQUID_API_KEY"}
	switch judge, name, _ := s.get("", "OMETSUKE_JUDGE"); judge {
	case "":
		for _, j := range []string{"jev", "liquid"} {
			if keys[j].Set() {
				cfg.Judge = j
				break
			}
		}
	case "jev", "liquid":
		if !keys[judge].Set() {
			cfg.missingProviderKey = fmt.Sprintf("%s names %s, but %s is not set", name, judge, keyNames[judge])
		}
		cfg.Judge = judge
	default:
		return fmt.Errorf("%s must be jev or liquid", name)
	}
	for _, u := range []struct {
		dst      *string
		key, def string
	}{
		{&cfg.TypesafeURL, "TYPESAFE_BASE_URL", defaultTypesafe},
		{&cfg.LiquidURL, "LIQUID_BASE_URL", defaultLiquid},
	} {
		v, name := s.str("", u.key, u.def)
		if v != "" && !isServiceURL(v) {
			return fmt.Errorf("%s must be an https URL, or http on a loopback host, without a user, a query or a fragment", name)
		}
		*u.dst = v
	}
	model, err := s.resolveModelEndpoint(false)
	if missing, ok := errors.AsType[missingModelKey](err); ok {
		if cfg.missingProviderKey == "" {
			cfg.missingProviderKey = missing.Error()
		}
	} else if err != nil {
		return err
	}
	cfg.LLM = model
	budget, name := s.str("", "OMETSUKE_BUDGET_USD", defaultBudget)
	micros, ok := parseBudget(budget)
	if !ok {
		return fmt.Errorf("%s must be US dollars a day from 0 to 10000, with at most two decimals, such as 1.00", name)
	}
	cfg.BudgetMicros = micros
	whenOut, name := s.str("", "OMETSUKE_BUDGET_WHEN_OUT", defaultWhenOut)
	if whenOut != "person" && whenOut != "record" {
		return fmt.Errorf("%s must be person or record", name)
	}
	cfg.WhenBudgetOut = whenOut
	return nil
}

// isUnixSocket reports whether v is an address health.SocketPath takes:
// unix:// followed by an absolute path other than the root. It is the one
// rule for a socket, the one the Tetragon dialer applies.
func isUnixSocket(v string) bool {
	_, err := health.SocketPath(v)
	return err == nil
}

// isLoopbackHTTP reports whether v is an http URL on a loopback host with no
// user, query or fragment.
func isLoopbackHTTP(v string) bool {
	u, ok := plainURL(v)
	return ok && u.Scheme == "http" && isLoopbackHost(u.Hostname())
}

// isServiceURL reports whether v is a base URL a credential may be sent to:
// https, or http on a loopback host, with no user, query or fragment.
func isServiceURL(v string) bool {
	u, ok := plainURL(v)
	return ok && (u.Scheme == "https" || u.Scheme == "http" && isLoopbackHost(u.Hostname()))
}

// plainURL parses v as an absolute URL with a host name and no user, query
// (not even a bare "?") or fragment.
func plainURL(v string) (*url.URL, bool) {
	u, err := url.Parse(v)
	if err != nil || u.User != nil || u.Hostname() == "" || u.RawQuery != "" || u.ForceQuery || strings.ContainsRune(v, '#') {
		return nil, false
	}
	return u, true
}

// isOperatorName reports whether v is 1 to 64 printable characters, not all
// spaces.
func isOperatorName(v string) bool {
	return utf8.ValidString(v) && strings.TrimSpace(v) != "" &&
		utf8.RuneCountInString(v) <= maxOperator && !strings.ContainsFunc(v, func(r rune) bool { return !unicode.IsPrint(r) })
}

// parseBudget reads a decimal number of dollars from 0 to 10000 with at most
// two decimals and returns it in millionths of a dollar.
func parseBudget(v string) (int64, bool) {
	whole, frac, dotted := strings.Cut(v, ".")
	if !isDigits(whole) || dotted && (len(frac) > 2 || !isDigits(frac)) {
		return 0, false
	}
	whole = strings.TrimLeft(whole, "0")
	if len(whole) > len(strconv.Itoa(maxBudgetDollars)) {
		return 0, false
	}
	dollars, _ := strconv.ParseInt("0"+whole, 10, 64)
	cents, _ := strconv.ParseInt((frac + "00")[:2], 10, 64)
	micros := dollars*1_000_000 + cents*10_000
	if micros > maxBudgetDollars*1_000_000 {
		return 0, false
	}
	return micros, true
}

// isDigits reports whether v is one or more ASCII digits.
func isDigits(v string) bool {
	return v != "" && !strings.ContainsFunc(v, func(r rune) bool { return r < '0' || r > '9' })
}

// checkDir accepts a path that is a directory, or, unless it must exist, a
// path where nothing is yet.
func checkDir(read FileReader, dir, name string, mustExist bool) error {
	mode, _, err := read(dir)
	switch {
	case err == nil && mode.IsDir():
		return nil
	case errors.Is(err, fs.ErrNotExist):
		if mustExist {
			return fmt.Errorf("%s: %s is not a directory that exists", name, dir)
		}
		return nil
	case err != nil && mode == 0:
		return fmt.Errorf("%s: %w", name, err)
	}
	return fmt.Errorf("%s: %s is not a directory", name, dir)
}
