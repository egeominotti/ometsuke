package httpapi

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	domaincat "github.com/egeominotti/ometsuke/internal/domain/catalog"
)

// Catalog serves read-only built-in policy, pack and decision graph templates.
type Catalog interface {
	Policies() []domaincat.PolicyTemplate
	Packs() []domaincat.PolicyPack
	Graphs() []domaincat.GraphTemplate
}

func (s *server) ListCatalogPolicies(_ context.Context, _ apitypes.ListCatalogPoliciesRequestObject) (apitypes.ListCatalogPoliciesResponseObject, error) {
	if s.catalog == nil {
		return nil, notBuilt()
	}
	items := s.catalog.Policies()
	out := make([]apitypes.CatalogPolicy, 0, len(items))
	for _, p := range items {
		out = append(out, apitypes.CatalogPolicy{
			ID:       p.ID,
			Name:     p.Name,
			Title:    p.Title,
			Category: apitypes.CatalogPolicyCategory(p.Category),
			Summary:  p.Summary,
			Mode:     p.Mode,
			Yaml:     p.YAML,
		})
	}
	return apitypes.ListCatalogPolicies200JSONResponse{Policies: out}, nil
}

func (s *server) ListCatalogGraphs(_ context.Context, _ apitypes.ListCatalogGraphsRequestObject) (apitypes.ListCatalogGraphsResponseObject, error) {
	if s.catalog == nil {
		return nil, notBuilt()
	}
	items := s.catalog.Graphs()
	out := make([]apitypes.CatalogGraph, 0, len(items))
	for _, g := range items {
		reqs := g.RequiredPolicies
		if reqs == nil {
			reqs = []string{}
		}
		mitre := g.MitreTechniques
		if mitre == nil {
			mitre = []string{}
		}
		out = append(out, apitypes.CatalogGraph{
			ID:               g.ID,
			Name:             g.Name,
			Title:            g.Title,
			Summary:          g.Summary,
			Revision:         g.Revision,
			RequiredPolicies: reqs,
			MitreTechniques:  mitre,
			Yaml:             g.YAML,
		})
	}
	return apitypes.ListCatalogGraphs200JSONResponse{Graphs: out}, nil
}
