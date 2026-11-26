package settings

import "context"

// ProviderEditor applies one operator edit against its read revision. Views
// describe credential availability; only updates can carry credential values.
type ProviderEditor interface {
	Providers() ProviderView
	SaveProviders(context.Context, ProviderUpdate) (ProviderView, error)
}

type JudgeEndpoint struct {
	BaseURL string
	HasKey  bool
}

type ModelEndpoint struct {
	JudgeEndpoint
	Provider, Model, Format string
}

type ProviderView struct {
	Revision, Judge, BudgetUSD, WhenOut string
	LLM                                 ModelEndpoint
	Jev, Liquid                         JudgeEndpoint
}

// A nil key preserves the existing credential at its original destination.
// An explicitly empty key removes it, even when startup supplied one.
type JudgeEdit struct {
	BaseURL string  `json:"base_url"`
	Key     *string `json:"key,omitempty"`
}

type ModelEdit struct {
	JudgeEdit
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Format   string `json:"format"`
}

type ProviderUpdate struct {
	Revision  string    `json:"revision"`
	Judge     string    `json:"judge"`
	BudgetUSD string    `json:"budget_usd"`
	WhenOut   string    `json:"when_out"`
	LLM       ModelEdit `json:"llm"`
	Jev       JudgeEdit `json:"jev"`
	Liquid    JudgeEdit `json:"liquid"`
}
