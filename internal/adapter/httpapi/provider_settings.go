package httpapi

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/settings"
)

func providerView(v settings.ProviderView) apitypes.ProviderConfiguration {
	endpoint := func(e settings.JudgeEndpoint) apitypes.JudgeProviderView {
		return apitypes.JudgeProviderView{BaseURL: e.BaseURL, HasKey: e.HasKey}
	}
	return apitypes.ProviderConfiguration{
		Revision: v.Revision, Judge: apitypes.ProviderConfigurationJudge(v.Judge),
		BudgetUsd: v.BudgetUSD, WhenOut: apitypes.ProviderConfigurationWhenOut(v.WhenOut),
		Jev: endpoint(v.Jev), Liquid: endpoint(v.Liquid),
		Llm: apitypes.ModelProviderView{BaseURL: v.LLM.BaseURL, HasKey: v.LLM.HasKey,
			Provider: v.LLM.Provider, Model: v.LLM.Model, Format: v.LLM.Format},
	}
}

func (s *server) GetProviderConfiguration(ctx context.Context, _ apitypes.GetProviderConfigurationRequestObject) (apitypes.GetProviderConfigurationResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids reading global provider settings"); err != nil {
		return nil, err
	}
	if s.providers == nil {
		return nil, notBuilt()
	}
	return apitypes.GetProviderConfiguration200JSONResponse(providerView(s.providers.Providers())), nil
}

func (s *server) UpdateProviderConfiguration(ctx context.Context, q apitypes.UpdateProviderConfigurationRequestObject) (apitypes.UpdateProviderConfigurationResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids updating global provider settings"); err != nil {
		return nil, err
	}
	if s.providers == nil {
		return nil, notBuilt()
	}
	b := q.Body
	update := settings.ProviderUpdate{
		Revision: b.Revision, Judge: string(b.Judge), BudgetUSD: b.BudgetUsd, WhenOut: string(b.WhenOut),
		Jev: settings.JudgeEdit(b.Jev), Liquid: settings.JudgeEdit(b.Liquid),
		LLM: settings.ModelEdit{JudgeEdit: settings.JudgeEdit{BaseURL: b.Llm.BaseURL, Key: b.Llm.Key}, Provider: b.Llm.Provider, Model: b.Llm.Model, Format: b.Llm.Format},
	}
	v, err := s.providers.SaveProviders(ctx, update)
	if err != nil {
		return nil, err
	}
	return apitypes.UpdateProviderConfiguration200JSONResponse(providerView(v)), nil
}
