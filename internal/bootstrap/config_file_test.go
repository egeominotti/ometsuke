package bootstrap

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const confPath = "/etc/ometsuke/ometsuke.env"

// parseWithFile is ParseConfig with the config file confPath holding data at
// the given mode.
func parseWithFile(t *testing.T, mode fs.FileMode, data string, args []string, env map[string]string) (Config, error) {
	t.Helper()
	files := filesOf(map[string]fakeFile{confPath: {mode: mode, data: data}})
	return ParseConfig(append([]string{"-config", confPath}, args...), envOf(env), files, account)
}

func TestConfigFileSetsASecretWithItsSource(t *testing.T) {
	cfg, err := parseWithFile(t, 0o600, "# credentials\n\nANTHROPIC_API_KEY=\"k1\"\n", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AnthropicKey.Reveal() != "k1" {
		t.Errorf("key = %q, want k1", cfg.AnthropicKey.Reveal())
	}
	if got, want := cfg.AnthropicKey.Source(), "the config file "+confPath; got != want {
		t.Errorf("Source = %q, want %q", got, want)
	}
	if cfg.ConfigFile != confPath {
		t.Errorf("ConfigFile = %q", cfg.ConfigFile)
	}
}

func TestTheEnvironmentBeatsTheConfigFile(t *testing.T) {
	cfg, err := parseWithFile(t, 0o600, "ANTHROPIC_API_KEY=k1\n", nil, map[string]string{"ANTHROPIC_API_KEY": "k2"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AnthropicKey.Reveal() != "k2" || cfg.AnthropicKey.Source() != "the environment (ANTHROPIC_API_KEY)" {
		t.Errorf("key %q from %q, want k2 from the environment", cfg.AnthropicKey.Reveal(), cfg.AnthropicKey.Source())
	}
}

func TestConfigFilePrecedence(t *testing.T) {
	file := "OMETSUKE_DATA=/file/data\nOMETSUKE_OPERATOR='file op'\nOMETSUKE_REPLAY=/file/r.jsonl\n"
	cfg, err := parseWithFile(t, 0o600, file, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DataDir != "/file/data" || cfg.Operator != "file op" || cfg.Replay != "/file/r.jsonl" {
		t.Errorf("the file was not used: %+v", cfg)
	}
	cfg, err = parseWithFile(t, 0o600, file, []string{"-operator", "flag op"}, map[string]string{"OMETSUKE_DATA": "/env/data"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DataDir != "/env/data" || cfg.Operator != "flag op" {
		t.Errorf("data %q, operator %q; want the environment's and the flag's", cfg.DataDir, cfg.Operator)
	}
}

func TestConfigFileFromTheEnvironment(t *testing.T) {
	files := filesOf(map[string]fakeFile{confPath: {mode: 0o600, data: "LIQUID_API_KEY=k3\n"}})
	cfg, err := ParseConfig(nil, envOf(map[string]string{"OMETSUKE_CONFIG": confPath}), files, account)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LiquidKey.Reveal() != "k3" || cfg.ConfigFile != confPath {
		t.Errorf("key %q, file %q", cfg.LiquidKey.Reveal(), cfg.ConfigFile)
	}
}

func TestConfigFileRefusals(t *testing.T) {
	tests := []struct {
		name string
		mode fs.FileMode
		data string
		want string
	}{
		{"readable by the group", 0o640, "ANTHROPIC_API_KEY=" + fakeKey + "\n", confPath + " is readable by others: run chmod 600 " + confPath},
		{"readable by anyone", 0o604, "ANTHROPIC_API_KEY=" + fakeKey + "\n", "run chmod 600"},
		{"a mistyped key", 0o600, "OMETSUKE_TETRAGN=x\n", `unknown key "OMETSUKE_TETRAGN" in ` + confPath},
		{"a line without =", 0o600, "# c\nANTHROPIC_API_KEY=a\n" + fakeKey + "\n", "line 3 of " + confPath},
		{"a key that is not a name", 0o600, "export ANTHROPIC_API_KEY=" + fakeKey + "\n", "line 1 of " + confPath},
		{"a key given twice", 0o600, "LIQUID_API_KEY=a\nLIQUID_API_KEY=" + fakeKey + "\n", `"LIQUID_API_KEY" appears twice in ` + confPath},
		{"a directory", fs.ModeDir | 0o700, "", confPath + " is not a regular file"},
		{"the config file naming itself", 0o600, "OMETSUKE_CONFIG=/other\n", `unknown key "OMETSUKE_CONFIG"`},
		{"a pasted token", 0o600, "fakeKey0123456789abcDEF==\n", "line 1 of " + confPath + ": unknown key (not shown)"},
		{"a token shaped like a name", 0o600, fakeKey[:4] + "_" + strings.ReplaceAll(fakeKey[5:], "-", "_") + "=x\n", "unknown key (not shown)"},
		{"a long known-prefix key", 0o600, "OMETSUKE_" + strings.Repeat("X", 32) + "=x\n", "line 1 of " + confPath + ": unknown key (not shown)"},
		{"a symbolic link", fs.ModeSymlink | 0o777, "", confPath + " is a symbolic link"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseWithFile(t, tt.mode, tt.data, nil, nil)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want it to contain %q", err, tt.want)
			}
			if strings.Contains(err.Error(), fakeKey) || strings.Contains(err.Error(), "0123456789") {
				t.Errorf("the error shows a value: %v", err)
			}
		})
	}
}

func TestAMissingConfigFileIsAnError(t *testing.T) {
	_, err := ParseConfig([]string{"-config", "/nowhere.env"}, envOf(nil), filesOf(nil), account)
	if !errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), "/nowhere.env") {
		t.Fatalf("err = %v, want a not-exist error naming the file", err)
	}
}

func TestConfigFileValues(t *testing.T) {
	data := "\r\n  # indented comment\r\nOMETSUKE_OPERATOR = \"quoted op\" \r\nOMETSUKE_LLM_MODEL='m'x'\nOMETSUKE_TETRAGON_FILTER=\"$HOME\"\nOMETSUKE_DOCKER=\"off'\n"
	_, err := parseWithFile(t, 0o600, data, nil, nil)
	if err == nil || !strings.Contains(err.Error(), "OMETSUKE_DOCKER") {
		t.Fatalf("err = %v, want the unmatched quotes of OMETSUKE_DOCKER refused as a docker address", err)
	}
	cfg, err := parseWithFile(t, 0o600, strings.Replace(data, "\"off'", "off", 1), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Operator != "quoted op" || cfg.LLMModel != "m'x" || cfg.TetragonFilter != "$HOME" || cfg.Docker != "off" {
		t.Errorf("values: operator %q, model %q, filter %q, docker %q", cfg.Operator, cfg.LLMModel, cfg.TetragonFilter, cfg.Docker)
	}
}

func TestReadLocalFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ometsuke.env")
	if err := os.WriteFile(path, []byte("LIQUID_API_KEY=k\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	mode, data, err := ReadLocalFile(path)
	if err != nil || mode.Perm() != 0o600 || !mode.IsRegular() || string(data) != "LIQUID_API_KEY=k\n" {
		t.Errorf("file: mode %v, data %q, err %v", mode, data, err)
	}
	mode, data, err = ReadLocalFile(dir)
	if err != nil || !mode.IsDir() || data != nil {
		t.Errorf("directory: mode %v, data %q, err %v; want its mode and no content", mode, data, err)
	}
	if _, _, err := ReadLocalFile(filepath.Join(dir, "missing")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing: err %v, want fs.ErrNotExist", err)
	}
	big := filepath.Join(dir, "big.env")
	if err := os.WriteFile(big, make([]byte, maxConfigFile+1), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ReadLocalFile(big); err == nil || !strings.Contains(err.Error(), "larger than") {
		t.Errorf("big: err %v, want a size refusal", err)
	}
}

func TestReadLocalFileRefusesSymbolicLinks(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "real.env")
	if err := os.WriteFile(target, []byte("LIQUID_API_KEY="+fakeKey+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.env")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	mode, data, err := ReadLocalFile(link)
	if err != nil || mode&fs.ModeSymlink == 0 || data != nil {
		t.Errorf("link to a file: mode %v, data %q, err %v; want the link's mode and no content", mode, data, err)
	}
	_, err = ParseConfig([]string{"-config", link}, envOf(nil), ReadLocalFile, account)
	if err == nil || !strings.Contains(err.Error(), link+" is a symbolic link") || strings.Contains(err.Error(), fakeKey) {
		t.Errorf("ParseConfig on a link: %v, want a refusal naming the link", err)
	}
	dirLink := filepath.Join(dir, "graphs")
	if err := os.Symlink(t.TempDir(), dirLink); err != nil {
		t.Fatal(err)
	}
	if mode, _, err := ReadLocalFile(dirLink); err != nil || !mode.IsDir() {
		t.Errorf("link to a directory: mode %v, err %v; want a directory", mode, err)
	}
}

func TestReadLocalFileRefusesAFileOfAnotherAccount(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root to give a file to another account; checkOwner is tested without it")
	}
	path := filepath.Join(t.TempDir(), "other.env")
	if err := os.WriteFile(path, []byte("LIQUID_API_KEY=k\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chown(path, 4242, 4242); err != nil {
		t.Fatal(err)
	}
	if _, data, err := ReadLocalFile(path); err == nil || !strings.Contains(err.Error(), "owned by another account") || data != nil {
		t.Errorf("err = %v, data %q; want a refusal and no content", err, data)
	}
}
