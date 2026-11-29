package httpapi

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/hardening"
)

// PostureReader evaluates read-only host kernel hardening checks.
type PostureReader func() hardening.Report

// AllowlistBuilder prepends a fail-closed matchBinaries In + NoPost selector to a policy YAML.
type AllowlistBuilder func(policyYAML, binary string) (yamlText, note string, err error)

func (s *server) GetKernelPosture(_ context.Context, _ apitypes.GetKernelPostureRequestObject) (apitypes.GetKernelPostureResponseObject, error) {
	if s.posture == nil {
		return nil, notBuilt()
	}
	return hardeningPostureToAPI(s.posture()), nil
}

func hardeningPostureToAPI(r hardening.Report) apitypes.GetKernelPosture200JSONResponse {
	checks := make([]apitypes.KernelPostureCheck, 0, len(r.Checks))
	for _, c := range r.Checks {
		checks = append(checks, apitypes.KernelPostureCheck{
			Key:           c.Key,
			Title:         c.Title,
			Category:      c.Category,
			Current:       c.Current,
			Recommended:   c.Recommended,
			Status:        apitypes.PostureStatus(c.Status),
			Remediation:   c.Remediation,
			RelatedPolicy: c.RelatedPolicy,
		})
	}
	return apitypes.GetKernelPosture200JSONResponse{
		Hardened:    r.Hardened,
		Exposed:     r.Exposed,
		Unavailable: r.Unavailable,
		Score:       r.Score,
		Checks:      checks,
	}
}

func (s *server) ListCatalogPacks(_ context.Context, _ apitypes.ListCatalogPacksRequestObject) (apitypes.ListCatalogPacksResponseObject, error) {
	if s.catalog == nil {
		return nil, notBuilt()
	}
	packs := s.catalog.Packs()
	out := make([]apitypes.CatalogPack, 0, len(packs))
	for _, p := range packs {
		out = append(out, apitypes.CatalogPack{
			ID:        p.ID,
			Title:     p.Title,
			Category:  apitypes.CatalogPolicyCategory(p.Category),
			Summary:   p.Summary,
			PolicyIds: p.PolicyIDs,
		})
	}
	return apitypes.ListCatalogPacks200JSONResponse{Packs: out}, nil
}

func (s *server) LoadPolicyPack(ctx context.Context, r apitypes.LoadPolicyPackRequestObject) (apitypes.LoadPolicyPackResponseObject, error) {
	if s.catalog == nil || s.policies == nil {
		return nil, notBuilt()
	}
	reason := strings.TrimSpace(r.Body.Reason)
	if reason == "" {
		return nil, errs.Invalid("Reason required", "Enter a reason for the audit seal.")
	}
	var packIDs []string
	var packTitle string
	for _, p := range s.catalog.Packs() {
		if p.ID == r.ID {
			packIDs = p.PolicyIDs
			packTitle = p.Title
			break
		}
	}
	if len(packIDs) == 0 {
		return nil, fmt.Errorf("policy pack %q: %w", r.ID, errs.ErrNotFound)
	}
	byID := make(map[string]struct{ name, yaml string })
	for _, p := range s.catalog.Policies() {
		byID[p.ID] = struct{ name, yaml string }{name: p.Name, yaml: p.YAML}
	}
	loaded := []string{}
	skipped := []string{}
	failed := []apitypes.PolicyPackLoadError{}
	sealReason := "Pack " + packTitle + ": " + reason
	for _, pid := range packIDs {
		tpl, ok := byID[pid]
		if !ok {
			failed = append(failed, apitypes.PolicyPackLoadError{Policy: pid, Error: "template missing from catalog"})
			continue
		}
		name, err := s.policies.Load(ctx, tpl.yaml, sealReason)
		switch {
		case err == nil:
			loaded = append(loaded, name)
		case errors.Is(err, errs.ErrConflict):
			skipped = append(skipped, tpl.name)
		default:
			failed = append(failed, apitypes.PolicyPackLoadError{Policy: tpl.name, Error: err.Error()})
		}
	}
	return apitypes.LoadPolicyPack200JSONResponse{
		PackID:  r.ID,
		Loaded:  loaded,
		Skipped: skipped,
		Failed:  failed,
	}, nil
}

func (s *server) DraftPolicyAllowlist(_ context.Context, r apitypes.DraftPolicyAllowlistRequestObject) (apitypes.DraftPolicyAllowlistResponseObject, error) {
	if s.allowlist == nil {
		return nil, notBuilt()
	}
	yamlText, note, err := s.allowlist(r.Body.Yaml, r.Body.Binary)
	if err != nil {
		return nil, err
	}
	return apitypes.DraftPolicyAllowlist200JSONResponse{
		Yaml:        yamlText,
		AddedBinary: strings.TrimSpace(r.Body.Binary),
		Note:        note,
	}, nil
}
