package e2e

import (
	"strings"
	"testing"
	"time"
)

func TestSavedProviderSettingsSurviveAnAbsentStartupKey(t *testing.T) {
	for _, tc := range []struct {
		name    string
		env     map[string]string
		missing string
	}{
		{"judge", map[string]string{"OMETSUKE_JUDGE": "liquid"}, "LIQUID_API_KEY"},
		{"custom model", map[string]string{"OMETSUKE_LLM_PROVIDER": "openai-chat", "OMETSUKE_LLM_BASE_URL": "https://unused.example/v1", "OMETSUKE_LLM_MODEL": "previous-model"}, "OMETSUKE_LLM_API_KEY"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			localDecisionEnv(t)
			data := t.TempDir()
			p := startSettingsIn(t, data, nil)
			var edit map[string]any
			p.getJSON(providerPath, &edit)
			for _, key := range []string{"jev", "liquid", "llm"} {
				delete(edit[key].(map[string]any), "has_key")
			}
			edit["llm"] = map[string]any{"provider": "ollama", "model": "saved-model", "format": "json", "base_url": "http://127.0.0.1:11434"}
			var saved map[string]any
			if code, _ := putProviders(t, p, edit, true); code != 200 {
				t.Fatalf("save: %d", code)
			}
			p.getJSON(providerPath, &saved)
			if err := p.stop(5 * time.Second); err != nil {
				t.Fatal(err)
			}
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			fresh := spawn(t, "-data", t.TempDir(), "-listen", testListenAddr)
			if code := exited(t, fresh); code != 2 || !strings.Contains(fresh.stderr.String(), tc.missing) {
				t.Fatalf("first run with missing startup credential: %d", code)
			}
			p = startSettingsIn(t, data, nil)
			var restored map[string]any
			p.getJSON(providerPath, &restored)
			if restored["revision"] != saved["revision"] || restored["llm"].(map[string]any)["model"] != "saved-model" || restored["judge"] != "none" {
				t.Fatal("restart lost the saved provider or its revision")
			}
			if err := p.stop(5 * time.Second); err != nil {
				t.Fatal(err)
			}
			t.Setenv("TYPESAFE_BASE_URL", "http://unsafe.example")
			unsafe := spawn(t, "-data", data, "-listen", testListenAddr)
			if code := exited(t, unsafe); code != 2 || !strings.Contains(unsafe.stderr.String(), "TYPESAFE_BASE_URL") {
				t.Fatalf("unsafe endpoint with saved settings: %d", code)
			}
		})
	}
}
