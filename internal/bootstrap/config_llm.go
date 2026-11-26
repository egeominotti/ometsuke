package bootstrap

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	llmProviderSetting = "OMETSUKE_LLM_PROVIDER"
	llmBaseSetting     = "OMETSUKE_LLM_BASE_URL"
	llmModelSetting    = "OMETSUKE_LLM_MODEL"
	llmFormatSetting   = "OMETSUKE_LLM_FORMAT"
	llmKeySetting      = "OMETSUKE_LLM_API_KEY"
	anthropicProvider  = "anthropic"
	anthropicBase      = "https://api.anthropic.com"
	anthropicKey       = "ANTHROPIC_API_KEY"
	defaultLLMModel    = "claude-opus-5-5"
	defaultLLMFormat   = "schema"
)

// ModelConfig is the selected language model and its destination-bound credential.
type ModelConfig struct {
	Provider, BaseURL, Model, Format string
	Key                              Secret
	keyless, legacy                  bool
}

func (m ModelConfig) enabled() bool { return m.Key.Set() || m.keyless }

type modelProvider struct {
	base, key, defaultModel string
}

var modelProviders = map[string]modelProvider{
	anthropicProvider:  {anthropicBase, anthropicKey, defaultLLMModel},
	"openai-chat":      {"https://api.openai.com/v1", "OPENAI_API_KEY", ""},
	"openai-responses": {"https://api.openai.com/v1", "OPENAI_API_KEY", ""},
	"gemini":           {"https://generativelanguage.googleapis.com/v1beta", "GEMINI_API_KEY", ""},
	"ollama":           {"http://localhost:11434", "", ""},
}

type missingModelKey string

func (e missingModelKey) Error() string { return string(e) }

func (s sources) resolveModelEndpoint(allowUnconfigured bool) (ModelConfig, error) {
	provider, name, explicitProvider := s.get("", llmProviderSetting)
	if !explicitProvider {
		provider = anthropicProvider
	}
	spec, ok := modelProviders[provider]
	if !ok {
		return ModelConfig{}, fmt.Errorf("%s must be anthropic, openai-chat, openai-responses, gemini or ollama", name)
	}

	model, name := s.str("", llmModelSetting, spec.defaultModel)
	if !utf8.ValidString(model) || strings.TrimSpace(model) == "" || strings.ContainsFunc(model, func(r rune) bool { return !unicode.IsPrint(r) }) {
		return ModelConfig{}, fmt.Errorf("%s must be a model name, not blank", name)
	}
	format, name, explicitFormat := s.get("", llmFormatSetting)
	if !explicitFormat {
		format = defaultLLMFormat
	}
	switch format {
	case "schema", "json", "prompt":
	default:
		return ModelConfig{}, fmt.Errorf("%s must be schema, json or prompt", name)
	}

	base, name, explicitBase := s.get("", llmBaseSetting)
	legacyBase := false
	if !explicitBase && provider == anthropicProvider {
		base, name, legacyBase = s.get("", "ANTHROPIC_BASE_URL")
	}
	if base == "" {
		base = spec.base
	}
	if !isServiceURL(base) {
		return ModelConfig{}, fmt.Errorf("%s must be an https URL, or http on a loopback host, without a user, a query or a fragment", name)
	}
	base = strings.TrimSuffix(base, "/")
	dest, _ := plainURL(base)
	local := isLoopbackHost(dest.Hostname())

	// Only the legacy Anthropic override can reuse its named key on a
	// non-vendor host. New custom endpoints need their own explicit key.
	var key Secret
	var err error
	if spec.key != "" && (base == spec.base || legacyBase) {
		key, err = s.secret(spec.key)
		if err != nil {
			return ModelConfig{}, err
		}
	}
	legacy := provider == anthropicProvider && !explicitProvider && !explicitBase && !explicitFormat && key.Set()
	if !key.Set() {
		key, err = s.secret(llmKeySetting)
		if err != nil {
			return ModelConfig{}, err
		}
	}
	config := ModelConfig{
		Provider: provider, BaseURL: base, Model: model, Format: format, Key: key,
		keyless: explicitProvider && local && !key.Set(),
		legacy:  legacy,
	}
	if !allowUnconfigured && explicitBase && base != spec.base && !local && !key.Set() {
		return config, missingModelKey(llmKeySetting + " is required for a custom remote " + llmBaseSetting)
	}
	return config, nil
}
