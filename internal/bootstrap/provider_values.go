package bootstrap

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/egeominotti/ometsuke/internal/app/settings"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func providerView(cfg Config, revision string) settings.ProviderView {
	endpoint := func(base string, key Secret) settings.JudgeEndpoint {
		return settings.JudgeEndpoint{BaseURL: base, HasKey: key.Set()}
	}
	m := cfg.LLM
	return settings.ProviderView{
		Revision: revision, Judge: cmp.Or(cfg.Judge, "none"), WhenOut: cfg.WhenBudgetOut,
		BudgetUSD: fmt.Sprintf("%d.%02d", cfg.BudgetMicros/1_000_000, (cfg.BudgetMicros%1_000_000)/10_000),
		Jev:       endpoint(cfg.TypesafeURL, cfg.TypesafeKey), Liquid: endpoint(cfg.LiquidURL, cfg.LiquidKey),
		LLM: settings.ModelEndpoint{JudgeEndpoint: endpoint(m.BaseURL, m.Key), Provider: cmp.Or(m.Provider, "off"), Format: m.Format, Model: m.Model},
	}
}

func invalidProvider(detail string) error { return errs.Invalid("Invalid provider settings", detail) }

// A startup key can be inherited only at its original destination. Dashboard
// keys are persisted separately so rotating an inherited environment key still works.
func endpointKey(e settings.JudgeEdit, initialBase string, initial Secret, source string) (Secret, error) {
	if e.Key == nil {
		if e.BaseURL == strings.TrimSuffix(initialBase, "/") {
			return initial, nil
		}
		return Secret{}, nil
	}
	if len(*e.Key) > 8192 {
		return Secret{}, invalidProvider("A credential exceeds the maximum length.")
	}
	if *e.Key == "" {
		return Secret{}, nil
	}
	s := sources{getenv: func(string) string { return "" }, file: map[string]string{llmKeySetting: *e.Key}, path: source}
	k, err := s.secret(llmKeySetting)
	if err != nil {
		return Secret{}, invalidProvider("Credentials must contain printable characters without spaces.")
	}
	return k, nil
}

func validateProviderURL(base string) bool {
	return len(base) <= 2048 && isServiceURL(base)
}

func configuredProviders(base Config, v settings.ProviderUpdate, source string, restoring bool) (Config, error) {
	cfg := base
	var err error
	if !validateProviderURL(v.Jev.BaseURL) || !validateProviderURL(v.Liquid.BaseURL) {
		return Config{}, invalidProvider("Use an HTTPS judge URL, or HTTP on loopback, without embedded credentials, query or fragment.")
	}
	cfg.TypesafeURL, cfg.LiquidURL = v.Jev.BaseURL, v.Liquid.BaseURL
	if cfg.TypesafeKey, err = endpointKey(v.Jev, base.TypesafeURL, base.TypesafeKey, source); err != nil {
		return Config{}, err
	}
	if cfg.LiquidKey, err = endpointKey(v.Liquid, base.LiquidURL, base.LiquidKey, source); err != nil {
		return Config{}, err
	}
	switch v.Judge {
	case "none":
		cfg.Judge = ""
	case "jev", "liquid":
		if !restoring && (v.Judge == "jev" && !cfg.TypesafeKey.Set() || v.Judge == "liquid" && !cfg.LiquidKey.Set()) {
			return Config{}, invalidProvider("Add a key for the selected judge or select no judge.")
		}
		cfg.Judge = v.Judge
	default:
		return Config{}, invalidProvider("Choose jev, Liquid AI or no judge.")
	}
	limit, ok := parseBudget(v.BudgetUSD)
	if !ok || (v.WhenOut != "person" && v.WhenOut != "record") {
		return Config{}, invalidProvider("Use a daily budget from 0.00 to 10000.00 and choose what happens when it runs out.")
	}
	cfg.BudgetMicros, cfg.WhenBudgetOut = limit, v.WhenOut

	m := v.LLM
	if m.Provider == "off" {
		cfg.LLM = ModelConfig{}
		return cfg, nil
	}
	if !validateProviderURL(m.BaseURL) || len(m.Model) > 256 || m.Model == "" || m.Format == "" || m.Provider == "" {
		return Config{}, invalidProvider("Choose a protocol, a model, an output format and a valid endpoint.")
	}
	inherited := base.LLM.Key
	if base.LLM.Provider != m.Provider {
		inherited = Secret{}
	}
	key, err := endpointKey(m.JudgeEdit, base.LLM.BaseURL, inherited, source)
	if err != nil {
		return Config{}, err
	}
	values := map[string]string{llmProviderSetting: m.Provider, llmBaseSetting: m.BaseURL, llmModelSetting: m.Model, llmFormatSetting: m.Format, llmKeySetting: key.Reveal()}
	s := sources{getenv: func(k string) string { return values[k] }}
	cfg.LLM, err = s.resolveModelEndpoint(true)
	if err != nil {
		return Config{}, invalidProvider(err.Error())
	}
	cfg.LLM.Key = key
	return cfg, nil
}
