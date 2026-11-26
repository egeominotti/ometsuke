package e2e

import (
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBinarySettingsShowCredentialSources(t *testing.T) {
	variables := []string{"TYPESAFE_API_KEY", "LIQUID_API_KEY", "ANTHROPIC_API_KEY"}
	keys := []string{"dummy-settings-jev", "dummy-settings-liquid", "dummy-settings-model"}
	for i, v := range variables {
		t.Setenv(v, keys[i])
	}
	for _, v := range []string{"TYPESAFE_BASE_URL", "LIQUID_BASE_URL", "ANTHROPIC_BASE_URL"} {
		t.Setenv(v, "http://127.0.0.1:1")
	}
	p := startSettings(t, keys)
	body := settingsBody(t, p, "/api/v1/settings", keys)
	for _, v := range variables {
		if !strings.Contains(body, "the environment ("+v+")") {
			t.Errorf("Settings did not name the source of %s", v)
		}
	}
	var result struct {
		Judgment struct{ Low, High, Cut string }
	}
	if err := json.Unmarshal([]byte(body), &result); err != nil {
		t.Fatal(err)
	}
	j := result.Judgment
	if j.Low != "0.15" || j.High != "0.85" || j.Cut != "0.90" {
		t.Errorf("shipped graph settings = %+v", j)
	}
	settingsBody(t, p, "/api/v1/status", keys)
	if err := p.stop(5 * time.Second); err != nil {
		t.Fatal(err)
	}
	assertNoCredentialValues(t, p.stderr.String(), keys)
}

func TestBinarySettingsNameTheConfigFileAndRefuseInsecurePermissions(t *testing.T) {
	key := "dummy-settings-file-token"
	keys := []string{key}
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("ANTHROPIC_BASE_URL", "http://127.0.0.1:1")
	conf := filepath.Join(t.TempDir(), "settings.env")
	if err := os.WriteFile(conf, []byte("ANTHROPIC_API_KEY="+key+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	p := startSettings(t, keys, "-config", conf)
	if body := settingsBody(t, p, "/api/v1/settings", keys); !strings.Contains(body, "the config file "+conf) {
		t.Error("Settings did not name the config file as the key source")
	}
	if err := p.stop(5 * time.Second); err != nil {
		t.Fatal(err)
	}
	assertNoCredentialValues(t, p.stderr.String(), keys)

	if err := os.Chmod(conf, 0o644); err != nil {
		t.Fatal(err)
	}
	p = spawn(t, "-config", conf)
	scrubSettingsLogs(t, p, keys)
	if code := exited(t, p); code != 2 {
		t.Errorf("exit = %d, want 2", code)
	}
	text := p.stderr.String()
	assertNoCredentialValues(t, text, keys)
	if !strings.Contains(text, "run chmod 600 "+conf) {
		t.Error("config permission refusal omitted the chmod instruction")
	}
}

func TestBinarySettingsRememberDockersAvailabilityAtStartup(t *testing.T) {
	dir, err := os.MkdirTemp("", "omdocker-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	path := filepath.Join(dir, "d.sock")
	p := startSettings(t, nil, "-docker", "unix://"+path)
	read := func() string {
		return settingsBody(t, p, "/api/v1/settings", nil)
	}
	const notice = "not found at start; start Ometsuke again once Docker runs"
	if !strings.Contains(read(), notice) {
		t.Fatal("Settings did not describe the missing Docker socket")
	}
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if !strings.Contains(read(), notice) {
		t.Fatal("Settings changed the Docker availability after startup")
	}
}

func startSettings(t *testing.T, keys []string, extra ...string) *proc {
	t.Helper()
	return startSettingsIn(t, t.TempDir(), keys, extra...)
}

func startSettingsIn(t *testing.T, data string, keys []string, extra ...string) *proc {
	t.Helper()
	addr := freeAddr(t)
	p := spawn(t, append([]string{"-listen", addr, "-data", data, "-docker", "off"}, extra...)...)
	scrubSettingsLogs(t, p, keys)
	p.base = "http://" + addr
	p.waitReady()
	return p
}

func settingsBody(t *testing.T, p *proc, path string, keys []string) string {
	t.Helper()
	r, body := p.fetch(http.MethodGet, path, "")
	assertNoCredentialValues(t, body, keys)
	if r.StatusCode != http.StatusOK {
		t.Fatalf("GET %s returned %d", path, r.StatusCode)
	}
	return body
}

func assertNoCredentialValues(t *testing.T, text string, keys []string) {
	t.Helper()
	for _, key := range keys {
		if strings.Contains(text, key) {
			t.Fatal("a credential value reached the output")
		}
	}
}

// The generic binary harness prints stderr when a test fails. Scrub the
// fake credentials first, even when the code under test leaks one.
func scrubSettingsLogs(t *testing.T, p *proc, keys []string) {
	t.Helper()
	t.Cleanup(func() {
		_ = p.stop(5 * time.Second)
		p.stderr.mu.Lock()
		defer p.stderr.mu.Unlock()
		text := p.stderr.buf.String()
		for _, key := range keys {
			text = strings.ReplaceAll(text, key, "[redacted]")
		}
		p.stderr.buf.Reset()
		p.stderr.buf.WriteString(text)
	})
}

func TestBinarySettingsIdentifyTheSelectedLanguageModel(t *testing.T) {
	for _, tc := range []struct {
		provider, model, base, wantBase, format, keyName, keyFrom, state string
	}{
		{"openai-chat", "my-org/model:custom", "https://model.example/prefix/v1", "https://model.example/prefix/v1", "prompt", "OMETSUKE_LLM_API_KEY", "the environment (OMETSUKE_LLM_API_KEY)", "in use"},
		{"openai-responses", "my-model", "", "https://api.openai.com/v1", "schema", "OPENAI_API_KEY", "the environment (OPENAI_API_KEY)", "in use"},
		{"gemini", "my-gemini-model", "", "https://generativelanguage.googleapis.com/v1beta", "json", "GEMINI_API_KEY", "the environment (GEMINI_API_KEY)", "in use"},
		{"ollama", "my-local-model:q4", "http://[::1]:11434", "http://[::1]:11434", "schema", "", "no key (local endpoint)", "in use"},
	} {
		t.Run(tc.provider, func(t *testing.T) {
			clearModelSettings(t)
			const value = "dummy-model-credential-for-settings"
			if tc.keyName != "" {
				t.Setenv(tc.keyName, value)
			}
			t.Setenv("OMETSUKE_LLM_PROVIDER", tc.provider)
			t.Setenv("OMETSUKE_LLM_MODEL", tc.model)
			t.Setenv("OMETSUKE_LLM_BASE_URL", tc.base)
			t.Setenv("OMETSUKE_LLM_FORMAT", tc.format)
			p := startSettings(t, []string{value})
			body := settingsBody(t, p, "/api/v1/settings", []string{value})
			var result struct {
				Links []struct{ Name, Address, State string }
			}
			if err := json.Unmarshal([]byte(body), &result); err != nil {
				t.Fatal(err)
			}
			link := result.Links[4]
			for _, want := range []string{tc.provider, tc.model, tc.wantBase, tc.format, tc.keyFrom} {
				if !strings.Contains(link.Address, want) {
					t.Errorf("missing %q in the Settings model row", want)
				}
			}
			if link.Name != "Language model" || link.State != tc.state {
				t.Errorf("model link name = %q, state = %q", link.Name, link.State)
			}
		})
	}
}
