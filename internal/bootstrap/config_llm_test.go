package bootstrap

import "testing"

// These cases verify validation before a model adapter can receive a credential.
func TestLLMRejectsInvalidRouting(t *testing.T) {
	tests := []struct {
		name   string
		values map[string]string
		field  string
	}{
		{"unknown protocol", map[string]string{"OMETSUKE_LLM_PROVIDER": "unknown"}, "OMETSUKE_LLM_PROVIDER"},
		{"missing model", map[string]string{"OMETSUKE_LLM_PROVIDER": "openai-responses"}, "OMETSUKE_LLM_MODEL"},
		{"unknown format", map[string]string{"OMETSUKE_LLM_FORMAT": "xml"}, "OMETSUKE_LLM_FORMAT"},
		{"URL with credentials", map[string]string{"OMETSUKE_LLM_BASE_URL": "https://user:" + fakeKey + "@example.com"}, "OMETSUKE_LLM_BASE_URL"},
		{"URL with query", map[string]string{"OMETSUKE_LLM_BASE_URL": "https://example.com/api?key=" + fakeKey}, "OMETSUKE_LLM_BASE_URL"},
		{"URL with fragment", map[string]string{"OMETSUKE_LLM_BASE_URL": "https://example.com/api#"}, "OMETSUKE_LLM_BASE_URL"},
		{"cleartext remote", map[string]string{"OMETSUKE_LLM_BASE_URL": "http://models.example/api"}, "OMETSUKE_LLM_BASE_URL"},
		{"remote cannot borrow canonical key", map[string]string{"OMETSUKE_LLM_PROVIDER": "openai-chat", "OMETSUKE_LLM_MODEL": "custom", "OMETSUKE_LLM_BASE_URL": "https://api.openai.com.example/v1", "OPENAI_API_KEY": fakeKey}, "OMETSUKE_LLM_API_KEY"},
		{"loopback names must be explicit", map[string]string{"OMETSUKE_LLM_PROVIDER": "ollama", "OMETSUKE_LLM_MODEL": "custom", "OMETSUKE_LLM_BASE_URL": "https://localhost.example/api"}, "OMETSUKE_LLM_API_KEY"},
		{"new remote Anthropic option cannot borrow legacy key", map[string]string{"OMETSUKE_LLM_BASE_URL": "https://models.example", "ANTHROPIC_BASE_URL": "https://models.example", "ANTHROPIC_API_KEY": fakeKey}, "OMETSUKE_LLM_API_KEY"},
		{"malformed dedicated key", map[string]string{"OMETSUKE_LLM_API_KEY": fakeKey + " pasted"}, "OMETSUKE_LLM_API_KEY"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { refused(t, nil, tc.values, tc.field) })
	}
}

func TestLLMSelectsOnlyTheCredentialForItsEndpoint(t *testing.T) {
	tests := []struct {
		name    string
		values  map[string]string
		source  string
		enabled bool
		legacy  bool
	}{
		{"ambient credentials do not select a provider", map[string]string{"OPENAI_API_KEY": fakeKey, "GEMINI_API_KEY": fakeKey}, "", false, false},
		{"OpenAI uses the canonical matching key first", map[string]string{llmProviderSetting: "openai-chat", llmModelSetting: "a/model", "OPENAI_API_KEY": fakeKey, llmKeySetting: "dedicated"}, "OPENAI_API_KEY", true, false},
		{"Gemini ignores unrelated credentials", map[string]string{llmProviderSetting: "gemini", llmModelSetting: "test", "OPENAI_API_KEY": fakeKey, anthropicKey: fakeKey}, "", false, false},
		{"canonical base allows trailing slash", map[string]string{llmProviderSetting: "openai-responses", llmModelSetting: "test", llmBaseSetting: "https://api.openai.com/v1/", "OPENAI_API_KEY": fakeKey}, "OPENAI_API_KEY", true, false},
		{"custom uses dedicated key despite ambient canonical credential", map[string]string{llmProviderSetting: "openai-chat", llmModelSetting: "vendor/test", llmBaseSetting: "https://router.example/prefix/v1", "OPENAI_API_KEY": fakeKey, llmKeySetting: "dedicated"}, llmKeySetting, true, false},
		{"local provider ignores foreign key", map[string]string{llmProviderSetting: "ollama", llmModelSetting: "test:q4", "OPENAI_API_KEY": fakeKey}, "", true, false},
		{"local base alone cannot enable a model", map[string]string{llmBaseSetting: "http://127.0.0.1:11434"}, "", false, false},
		{"explicit local Anthropic has no credential", map[string]string{llmProviderSetting: "anthropic", llmBaseSetting: "http://localhost:11434", anthropicKey: fakeKey}, "", true, false},
		{"legacy Anthropic", map[string]string{"ANTHROPIC_BASE_URL": "http://127.0.0.1:9", anthropicKey: fakeKey}, anthropicKey, true, true},
		{"absent legacy key leaves its endpoint disabled", map[string]string{"ANTHROPIC_BASE_URL": "https://claude-proxy.example"}, "", false, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := parse(nil, tc.values)
			if err != nil {
				t.Fatal(err)
			}
			source := ""
			if tc.source != "" {
				source = "the environment (" + tc.source + ")"
			}
			if cfg.LLM.Key.Source() != source || cfg.LLM.enabled() != tc.enabled || cfg.LLM.legacy != tc.legacy {
				t.Fatalf("source = %q, enabled = %t, legacy = %t", cfg.LLM.Key.Source(), cfg.LLM.enabled(), cfg.LLM.legacy)
			}
		})
	}
}

func TestLLMSettingsFromAnOwnerOnlyFile(t *testing.T) {
	file := "OMETSUKE_LLM_PROVIDER=openai-chat\nOMETSUKE_LLM_MODEL=owner/selection\nOMETSUKE_LLM_BASE_URL=https://router.example/prefix/v1\n" +
		"OMETSUKE_LLM_API_KEY=" + fakeKey + "\nOMETSUKE_LLM_FORMAT=json\nOPENAI_API_KEY=unrelated\nGEMINI_API_KEY=unrelated\n"
	cfg, err := parseWithFile(t, 0o600, file, nil, map[string]string{llmModelSetting: "owner/override"})
	if err != nil {
		t.Fatal(err)
	}
	m := cfg.LLM
	if m.Provider != "openai-chat" || m.Model != "owner/override" || m.BaseURL != "https://router.example/prefix/v1" ||
		m.Format != "json" || m.Key.Source() != "the config file "+confPath || m.Key.Reveal() != fakeKey || !m.enabled() {
		t.Fatalf("model settings = %+v", m)
	}
}
