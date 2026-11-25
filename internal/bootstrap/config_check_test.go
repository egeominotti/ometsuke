package bootstrap

import (
	"io/fs"
	"strings"
	"testing"
)

func TestSources(t *testing.T) {
	cfg, err := parse(nil, nil)
	if err != nil || cfg.Tetragon != "" || cfg.Replay != "" {
		t.Fatalf("neither source: %+v, %v; want first run", cfg, err)
	}
	cfg, err = parse([]string{"-tetragon", "unix:///var/run/tetragon/tetragon.sock"}, nil)
	if err != nil || cfg.Tetragon != "unix:///var/run/tetragon/tetragon.sock" {
		t.Fatalf("live: %+v, %v", cfg, err)
	}
	for _, tc := range []struct {
		name string
		args []string
		env  map[string]string
	}{
		{"both flags", []string{"-tetragon", "unix:///x", "-replay", "y"}, nil},
		{"flag and environment", []string{"-replay", "y"}, map[string]string{"OMETSUKE_TETRAGON": "unix:///x"}},
		{"environment and flag", []string{"-tetragon", "unix:///x"}, map[string]string{"OMETSUKE_REPLAY": "y"}},
	} {
		if _, err := parse(tc.args, tc.env); err == nil || err.Error() != "give -tetragon or -replay, not both" {
			t.Errorf("%s: err = %v, want the sentence", tc.name, err)
		}
	}
}

// refused runs ParseConfig and wants an error that contains each of want.
func refused(t *testing.T, args []string, env map[string]string, want ...string) {
	t.Helper()
	_, err := parse(args, env)
	if err == nil {
		t.Fatalf("ParseConfig(%q, %v) = nil, want an error", args, env)
	}
	for _, w := range want {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("ParseConfig(%q, %v) = %v, want it to contain %q", args, env, err, w)
		}
	}
}

func TestTetragonAddressRules(t *testing.T) {
	for _, bad := range []string{"tcp://1.2.3.4:54321", "unix://relative.sock", "localhost:54321", "unix://", "unix:///"} {
		refused(t, []string{"-tetragon", bad}, nil, "-tetragon", "unix://")
	}
	refused(t, nil, map[string]string{"OMETSUKE_TETRAGON": "tcp://1.2.3.4:54321"}, "OMETSUKE_TETRAGON")
	refused(t, []string{"-tetragon-metrics", "http://10.0.0.5:2112/metrics"}, nil, "-tetragon-metrics", "loopback")
	refused(t, []string{"-tetragon-metrics", "https://127.0.0.1:2112/metrics"}, nil, "-tetragon-metrics", "http")
	refused(t, []string{"-tetragon-metrics", "http://u:p@127.0.0.1:2112/metrics"}, nil, "-tetragon-metrics")
	for _, ok := range []string{"http://127.0.0.1:2112/metrics", "http://localhost:2112/metrics", "http://[::1]:2112/metrics"} {
		if cfg, err := parse([]string{"-tetragon-metrics", ok}, nil); err != nil || cfg.TetragonMetrics != ok {
			t.Errorf("-tetragon-metrics %s: %+v, %v", ok, cfg, err)
		}
	}
	filter := `{"event_set":["PROCESS_EXEC"]}`
	if cfg, err := parse([]string{"-tetragon-filter", filter}, nil); err != nil || cfg.TetragonFilter != filter {
		t.Errorf("filter: %+v, %v", cfg, err)
	}
	if _, err := parse([]string{"-tetragon-filter", strings.Repeat("é", 1024)}, nil); err != nil {
		t.Errorf("a filter of 1,024 characters: %v", err)
	}
	refused(t, []string{"-tetragon-filter", strings.Repeat("a", 1025)}, nil, "-tetragon-filter", "1,024")
}

func TestServiceURLRules(t *testing.T) {
	refused(t, nil, map[string]string{"TYPESAFE_BASE_URL": "http://example.com"}, "TYPESAFE_BASE_URL", "https")
	refused(t, nil, map[string]string{"LIQUID_BASE_URL": "ftp://127.0.0.1"}, "LIQUID_BASE_URL")
	refused(t, nil, map[string]string{"ANTHROPIC_BASE_URL": "https://user:" + fakeKey + "@example.com"}, "ANTHROPIC_BASE_URL")
	cfg, err := parse(nil, map[string]string{
		"TYPESAFE_BASE_URL":  "http://127.0.0.1:9",
		"LIQUID_BASE_URL":    "https://liquid.example",
		"ANTHROPIC_BASE_URL": "http://localhost:8080/v1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.TypesafeURL != "http://127.0.0.1:9" || cfg.LiquidURL != "https://liquid.example" || cfg.AnthropicURL != "http://localhost:8080/v1" {
		t.Errorf("urls: %q %q %q", cfg.TypesafeURL, cfg.LiquidURL, cfg.AnthropicURL)
	}
	if cfg, err := parse(nil, nil); err != nil || cfg.AnthropicURL != "" {
		t.Errorf("ANTHROPIC_BASE_URL default = %q, %v; want empty, the SDK's own", cfg.AnthropicURL, err)
	}
	if _, err := parse(nil, map[string]string{"ANTHROPIC_BASE_URL": "https://user:" + fakeKey + "@example.com"}); err == nil || strings.Contains(err.Error(), fakeKey) {
		t.Errorf("err = %v, want a refusal that does not show the value", err)
	}
	for _, key := range []string{"TYPESAFE_BASE_URL", "LIQUID_BASE_URL", "ANTHROPIC_BASE_URL"} {
		for _, bad := range []string{"https://:443", "http://:8080", "https://example.com/?", "https://example.com/?a=1", "https://example.com/#f"} {
			refused(t, nil, map[string]string{key: bad}, key)
		}
	}
	for _, bad := range []string{"http://:2112/metrics", "http://127.0.0.1:2112/metrics?x=1", "http://127.0.0.1:2112/metrics?", "http://127.0.0.1:2112/metrics#f"} {
		refused(t, []string{"-tetragon-metrics", bad}, nil, "-tetragon-metrics")
	}
}

func TestBudgetRules(t *testing.T) {
	for value, micros := range map[string]int64{"2.50": 2_500_000, "0": 0, "0.5": 500_000, "10000": 10_000_000_000, "10000.00": 10_000_000_000, "007.07": 7_070_000} {
		cfg, err := parse(nil, map[string]string{"OMETSUKE_BUDGET_USD": value})
		if err != nil || cfg.BudgetMicros != micros {
			t.Errorf("OMETSUKE_BUDGET_USD=%s: %d, %v; want %d", value, cfg.BudgetMicros, err, micros)
		}
	}
	for _, bad := range []string{"-1", "1.005", "abc", "10000.01", "1e3", "1.", ".5", " 1", "99999999999999999999"} {
		refused(t, nil, map[string]string{"OMETSUKE_BUDGET_USD": bad}, "OMETSUKE_BUDGET_USD")
	}
	if cfg, err := parse(nil, map[string]string{"OMETSUKE_BUDGET_WHEN_OUT": "record"}); err != nil || cfg.WhenBudgetOut != "record" {
		t.Errorf("record: %+v, %v", cfg, err)
	}
	refused(t, nil, map[string]string{"OMETSUKE_BUDGET_WHEN_OUT": "stop"}, "OMETSUKE_BUDGET_WHEN_OUT", "person", "record")
	refused(t, nil, map[string]string{"OMETSUKE_LLM_MODEL": "  "}, "OMETSUKE_LLM_MODEL")
	if cfg, err := parse(nil, map[string]string{"OMETSUKE_LLM_MODEL": "claude-sonnet-5"}); err != nil || cfg.LLMModel != "claude-sonnet-5" {
		t.Errorf("model: %+v, %v", cfg, err)
	}
}

func TestJudgeRules(t *testing.T) {
	refused(t, nil, map[string]string{"OMETSUKE_JUDGE": "liquid"}, "LIQUID_API_KEY")
	refused(t, nil, map[string]string{"OMETSUKE_JUDGE": "jev", "LIQUID_API_KEY": "k"}, "TYPESAFE_API_KEY")
	refused(t, nil, map[string]string{"OMETSUKE_JUDGE": "d1"}, "OMETSUKE_JUDGE", "jev", "liquid")
	for _, tc := range []struct {
		env  map[string]string
		want string
	}{
		{map[string]string{"TYPESAFE_API_KEY": "k"}, "jev"},
		{map[string]string{"LIQUID_API_KEY": "k"}, "liquid"},
		{map[string]string{"TYPESAFE_API_KEY": "k", "LIQUID_API_KEY": "k"}, "jev"},
		{map[string]string{"TYPESAFE_API_KEY": "k", "LIQUID_API_KEY": "k", "OMETSUKE_JUDGE": "liquid"}, "liquid"},
		{nil, ""},
	} {
		if cfg, err := parse(nil, tc.env); err != nil || cfg.Judge != tc.want {
			t.Errorf("env %v: judge %q, %v; want %q", tc.env, cfg.Judge, err, tc.want)
		}
	}
	cfg, err := parse(nil, map[string]string{"TYPESAFE_API_KEY": "t", "ANTHROPIC_API_KEY": "a"})
	if err != nil || cfg.TypesafeKey.Source() != "the environment (TYPESAFE_API_KEY)" || cfg.AnthropicKey.Reveal() != "a" || cfg.LiquidKey.Set() {
		t.Errorf("keys: %+v, %v", cfg, err)
	}
}

func TestOperatorRules(t *testing.T) {
	if cfg, err := parse(nil, nil); err != nil || cfg.Operator != "alice" {
		t.Errorf("default operator %q, %v; want the account", cfg.Operator, err)
	}
	if cfg, err := parse([]string{"-operator", "Ada Lovelace"}, map[string]string{"OMETSUKE_OPERATOR": "env"}); err != nil || cfg.Operator != "Ada Lovelace" {
		t.Errorf("flag operator %q, %v", cfg.Operator, err)
	}
	if cfg, err := parse(nil, map[string]string{"OMETSUKE_OPERATOR": strings.Repeat("é", 64)}); err != nil || cfg.Operator == "" {
		t.Errorf("64 characters: %v", err)
	}
	for _, bad := range []string{strings.Repeat("a", 65), "a\nb", "a\x1b[31m", "   ", "\xff"} {
		refused(t, []string{"-operator", bad}, nil, "-operator", "64 printable characters")
	}
	_, err := ParseConfig(nil, envOf(nil), filesOf(nil), func() string { return "" })
	if err == nil || !strings.Contains(err.Error(), "-operator") {
		t.Errorf("an account with no name: %v, want a request for -operator", err)
	}
}

func TestDockerRules(t *testing.T) {
	for _, ok := range []string{"off", "unix:///run/docker.sock"} {
		if cfg, err := parse([]string{"-docker", ok}, nil); err != nil || cfg.Docker != ok {
			t.Errorf("-docker %s: %+v, %v", ok, cfg, err)
		}
	}
	for _, bad := range []string{"tcp://127.0.0.1:2375", "unix://docker.sock", "OFF", ""} {
		refused(t, []string{"-docker", bad}, nil, "-docker", "off")
	}
}

func TestDirectoryRules(t *testing.T) {
	files := filesOf(map[string]fakeFile{
		"/srv/graphs":   {mode: fs.ModeDir | 0o755},
		"/srv/policies": {mode: fs.ModeDir | 0o700},
		"/srv/file":     {mode: 0o600},
	})
	p := func(args ...string) (Config, error) { return ParseConfig(args, envOf(nil), files, account) }
	if cfg, err := p("-graphs", "/srv/graphs", "-policies", "/srv/policies"); err != nil || cfg.GraphsDir != "/srv/graphs" || cfg.PoliciesDir != "/srv/policies" {
		t.Errorf("directories: %+v, %v", cfg, err)
	}
	if cfg, err := p("-policies", "/srv/new-policies"); err != nil || cfg.PoliciesDir != "/srv/new-policies" {
		t.Errorf("a policies directory still to create: %+v, %v", cfg, err)
	}
	if cfg, err := p("-data", "/var/lib/ometsuke"); err != nil || cfg.PoliciesDir != "/var/lib/ometsuke/policies" || cfg.GraphsDir != "" {
		t.Errorf("defaults: %+v, %v", cfg, err)
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"-graphs", "/srv/missing"}, "-graphs"},
		{[]string{"-graphs", "/srv/file"}, "not a directory"},
		{[]string{"-policies", "/srv/file"}, "not a directory"},
	} {
		if _, err := p(tc.args...); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%q: err = %v, want %q", tc.args, err, tc.want)
		}
	}
}

func TestMCPRules(t *testing.T) {
	for _, tc := range []struct {
		args []string
		env  string
		want bool
	}{
		{nil, "", false}, {[]string{"-mcp"}, "", true}, {nil, "1", true}, {nil, "true", true},
		{nil, "0", false}, {nil, "false", false}, {[]string{"-mcp=false"}, "1", false},
	} {
		cfg, err := parse(tc.args, map[string]string{"OMETSUKE_MCP": tc.env})
		if err != nil || cfg.MCP != tc.want {
			t.Errorf("%q, OMETSUKE_MCP=%q: %v, %v; want %v", tc.args, tc.env, cfg.MCP, err, tc.want)
		}
	}
	refused(t, nil, map[string]string{"OMETSUKE_MCP": "yes"}, "OMETSUKE_MCP")
}

func TestCredentialsRefuseSpacesAndControlCharacters(t *testing.T) {
	for _, key := range []string{"TYPESAFE_API_KEY", "LIQUID_API_KEY", "ANTHROPIC_API_KEY"} {
		for _, bad := range []string{fakeKey + " x", fakeKey + "\n", "\t" + fakeKey, fakeKey + "\x1b[0m", fakeKey + " ", fakeKey + "\xff"} {
			_, err := parse(nil, map[string]string{key: bad})
			if err == nil || !strings.Contains(err.Error(), key) || strings.Contains(err.Error(), fakeKey) {
				t.Errorf("%s=%q: err = %v, want a refusal naming the key and not the value", key, bad, err)
			}
		}
	}
	_, err := parseWithFile(t, 0o600, "ANTHROPIC_API_KEY=\""+fakeKey+" x\"\n", nil, nil)
	if err == nil || !strings.Contains(err.Error(), "ANTHROPIC_API_KEY in "+confPath) || strings.Contains(err.Error(), fakeKey) {
		t.Errorf("a key with a space in the file: %v", err)
	}
	if cfg, err := parse(nil, map[string]string{"ANTHROPIC_API_KEY": "sk-ant_FAKE.0123+/="}); err != nil || !cfg.AnthropicKey.Set() {
		t.Errorf("a key of printable characters: %v", err)
	}
}

func TestSourcesExcludeEachOtherFromTheFile(t *testing.T) {
	_, err := parseWithFile(t, 0o600, "OMETSUKE_REPLAY=/r.jsonl\n", []string{"-tetragon", "unix:///x"}, nil)
	if err == nil || err.Error() != "give -tetragon or -replay, not both" {
		t.Errorf("err = %v, want the sentence", err)
	}
}
