package bootstrap

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/settings"
)

func TestSettingsFactsAndViewKeepOnlyCredentialSources(t *testing.T) {
	const env = "the environment (TYPESAFE_API_KEY)"
	const file = "the config file /srv/ometsuke/env"
	keys := []string{"dummy-settings-1", "dummy-settings-2", "dummy-settings-3"}
	f := factsOf(Config{Judge: "jev", TypesafeKey: newSecret(keys[0], env), LiquidKey: newSecret(keys[1], file), LLM: ModelConfig{Provider: "anthropic", BaseURL: anthropicBase, Model: defaultLLMModel, Format: defaultLLMFormat, Key: newSecret(keys[2], file)}})
	body, err := json.Marshal(settings.New(f, nil, nil, nil).View(t.Context()))
	if err != nil {
		t.Fatal(err)
	}
	for _, output := range []string{fmt.Sprintf("%+v", f), string(body)} {
		for _, key := range keys {
			if strings.Contains(output, key) {
				t.Fatal("Settings exposed a credential value")
			}
		}
		if !strings.Contains(output, env) || !strings.Contains(output, file) {
			t.Fatal("Settings omitted a credential source")
		}
	}
	if got := factsOf(Config{}); got.JevKeyFrom != "" || got.LiquidKeyFrom != "" || got.ModelKeyFrom != "" {
		t.Fatal("an unset credential has a source")
	}
}
