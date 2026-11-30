package bootstrap

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
)

// maxConfigFile is the largest config file ReadLocalFile reads.
const maxConfigFile = 64 << 10

// fileKeys are the settings a config file may hold: every environment
// variable ParseConfig reads except OMETSUKE_CONFIG itself.
var fileKeys = map[string]bool{
	"OMETSUKE_LISTEN": true, "OMETSUKE_DATA": true, "OMETSUKE_REPLAY": true, "OMETSUKE_REPLAY_SPEED": true,
	"OMETSUKE_TETRAGON": true, "OMETSUKE_TETRAGON_METRICS": true, "OMETSUKE_TETRAGON_FILTER": true,
	"OMETSUKE_DOCKER": true, "OMETSUKE_CRI": true, "OMETSUKE_POLICIES": true, "OMETSUKE_GRAPHS": true, "OMETSUKE_OPERATOR": true,
	"OMETSUKE_MCP": true, "OMETSUKE_JUDGE": true, "OMETSUKE_OPERATOR_LINK": true,
	"TYPESAFE_API_KEY": true, "LIQUID_API_KEY": true, anthropicKey: true, "OPENAI_API_KEY": true, "GEMINI_API_KEY": true,
	"TYPESAFE_BASE_URL": true, "LIQUID_BASE_URL": true, "ANTHROPIC_BASE_URL": true,
	llmProviderSetting: true, llmBaseSetting: true, llmModelSetting: true, llmKeySetting: true, llmFormatSetting: true,
	"OMETSUKE_BUDGET_USD": true, "OMETSUKE_BUDGET_WHEN_OUT": true,
	"OMETSUKE_AUTH_MODE": true, "OMETSUKE_AUTH_DEFAULT_ROLE": true, "OMETSUKE_AUTH_TOKENS": true,
	"OMETSUKE_OIDC_ISSUER": true, "OMETSUKE_OIDC_CLIENT_ID": true, "OMETSUKE_OIDC_CLIENT_SECRET": true,
	"OMETSUKE_OIDC_REDIRECT_URL": true, "OMETSUKE_OIDC_ROLE_CLAIM": true, "OMETSUKE_OIDC_CLUSTER_CLAIM": true,
	"OMETSUKE_OIDC_ADMIN_GROUPS": true, "OMETSUKE_OIDC_OPERATOR_GROUPS": true, "OMETSUKE_SESSION_SECRET": true,
	"OMETSUKE_TLS_CERT": true, "OMETSUKE_TLS_PRIV": true, "OMETSUKE_TLS_KEY": true,
	"OMETSUKE_ALLOWED_HOSTS": true, "OMETSUKE_ALLOW_INSECURE_HTTP": true, "OMETSUKE_FLEET_NODE_TOKEN": true,
	"OMETSUKE_AGENT_BINARIES": true, "OMETSUKE_ALLOW_SSH_DEPLOY": true, "OMETSUKE_DFIR_INTERVAL": true,
	"OMETSUKE_HUB_PUBLIC_URL": true, "OMETSUKE_METRICS_EXPOSE": true, "OMETSUKE_REQUIRE_FOUR_EYES": true,
	"OMETSUKE_RETENTION_DAYS": true, "OMETSUKE_SIGNING_KEY": true,
	"OMETSUKE_WORM_S3_ENDPOINT": true, "OMETSUKE_WORM_S3_BUCKET": true, "OMETSUKE_WORM_S3_REGION": true,
	"OMETSUKE_WORM_S3_PREFIX": true, "OMETSUKE_WORM_S3_ACCESS_KEY": true, "OMETSUKE_WORM_S3_SECRET_KEY": true,
	"OMETSUKE_WORM_S3_RETENTION_DAYS": true, "OMETSUKE_WORM_S3_INTERVAL": true,
}

// readConfigFile reads the settings of the config file at path: lines of
// KEY=VALUE, where blank lines and lines starting with # are skipped and a
// value in matching single or double quotes loses them; nothing is expanded.
// The file must be a regular file, not a symbolic link, with no group or other
// permission bit, and every key must be one ParseConfig reads, once. An error
// names the file and the line, and a key only when showableKey allows it;
// never a value.
func readConfigFile(path string, read FileReader) (map[string]string, error) {
	mode, data, err := read(path)
	if err != nil {
		return nil, fmt.Errorf("config file: %w", err)
	}
	if mode&fs.ModeSymlink != 0 {
		return nil, fmt.Errorf("config file %s is a symbolic link: name the file itself", path)
	}
	if !mode.IsRegular() {
		return nil, fmt.Errorf("config file %s is not a regular file", path)
	}
	if mode.Perm()&0o077 != 0 {
		return nil, fmt.Errorf("%s is readable by others: run chmod 600 %s", path, path)
	}
	settings := map[string]string{}
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		switch {
		case !found:
			return nil, fmt.Errorf("line %d of %s has no \"=\": write KEY=VALUE", i+1, path)
		case !isSettingName(key):
			return nil, fmt.Errorf("line %d of %s does not start with a setting name: write KEY=VALUE", i+1, path)
		case !fileKeys[key] && showableKey(key):
			return nil, fmt.Errorf("unknown key %q in %s", key, path)
		case !fileKeys[key]:
			return nil, fmt.Errorf("line %d of %s: unknown key (not shown)", i+1, path)
		}
		if _, twice := settings[key]; twice {
			return nil, fmt.Errorf("key %q appears twice in %s", key, path)
		}
		settings[key] = unquote(strings.TrimSpace(value))
	}
	return settings, nil
}

// isSettingName reports whether key is shaped like an environment variable,
// so that an error may name it: whatever else is left of "=" could be a
// mistyped value.
func isSettingName(key string) bool {
	if key == "" || key[0] >= '0' && key[0] <= '9' {
		return false
	}
	for _, c := range key {
		if !(c == '_' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}

// unquote removes one pair of matching single or double quotes.
func unquote(v string) string {
	if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
		return v[1 : len(v)-1]
	}
	return v
}

// ReadLocalFile is the FileReader on the local file system. It returns the
// mode of any file and reads only a regular file of at most 64 KiB that is
// not a symbolic link (opened without following one, where the system can)
// and belongs to the account that runs Ometsuke or to root; it is the file it
// stated, so a device or a pipe is never opened. A symbolic link answers its
// own mode, with no content, unless it leads to a directory: then it answers
// the directory's, since the directory settings may be links.
func ReadLocalFile(path string) (fs.FileMode, []byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return 0, nil, err
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		if target, err := os.Stat(path); err == nil && target.IsDir() {
			return target.Mode(), nil, nil
		}
		return info.Mode(), nil, nil
	}
	if !info.Mode().IsRegular() {
		return info.Mode(), nil, nil
	}
	f, err := openNoFollow(path)
	if err != nil {
		return info.Mode(), nil, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil {
		return info.Mode(), nil, err
	}
	if !os.SameFile(info, opened) {
		return info.Mode(), nil, fmt.Errorf("%s changed while it was opened", path)
	}
	if err := checkOwner(path, opened, os.Geteuid()); err != nil {
		return opened.Mode(), nil, err
	}
	data, err := io.ReadAll(io.LimitReader(f, maxConfigFile+1))
	if err != nil {
		return opened.Mode(), nil, err
	}
	if len(data) > maxConfigFile {
		return opened.Mode(), nil, fmt.Errorf("%s is larger than %d KiB", path, maxConfigFile>>10)
	}
	return opened.Mode(), data, nil
}
