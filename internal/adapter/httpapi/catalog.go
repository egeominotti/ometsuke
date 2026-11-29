package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"sync"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	domaincat "github.com/egeominotti/ometsuke/internal/domain/catalog"
)

// Catalog serves read-only built-in policy, pack and decision graph templates.
type Catalog interface {
	Policies() []domaincat.PolicyTemplate
	Packs() []domaincat.PolicyPack
	Graphs() []domaincat.GraphTemplate
}

type cachedJSON struct {
	once sync.Once
	body []byte
	etag string
}

type catalogCache struct {
	policies cachedJSON
	graphs   cachedJSON
	packs    cachedJSON
}

func (c *cachedJSON) get(build func() any) ([]byte, string) {
	c.once.Do(func() {
		raw, err := json.Marshal(build())
		if err != nil {
			return
		}
		sum := sha256.Sum256(raw)
		c.body = raw
		c.etag = `"` + hex.EncodeToString(sum[:16]) + `"`
	})
	return c.body, c.etag
}

// preencodedCatalogResponse writes immutable pre-marshaled JSON bytes with zero
// per-request serialization allocations and an ETag header.
type preencodedCatalogResponse struct {
	body []byte
	etag string
}

func (r preencodedCatalogResponse) write(w http.ResponseWriter) error {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, max-age=300")
	if r.etag != "" {
		w.Header().Set("ETag", r.etag)
	}
	w.WriteHeader(http.StatusOK)
	_, err := w.Write(r.body)
	return err
}

func (r preencodedCatalogResponse) VisitListCatalogPoliciesResponse(w http.ResponseWriter) error {
	return r.write(w)
}

func (r preencodedCatalogResponse) VisitListCatalogGraphsResponse(w http.ResponseWriter) error {
	return r.write(w)
}

func (r preencodedCatalogResponse) VisitListCatalogPacksResponse(w http.ResponseWriter) error {
	return r.write(w)
}

func (s *server) ListCatalogPolicies(_ context.Context, _ apitypes.ListCatalogPoliciesRequestObject) (apitypes.ListCatalogPoliciesResponseObject, error) {
	if s.catalog == nil {
		return nil, notBuilt()
	}
	body, etag := s.catCache.policies.get(func() any {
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
		return apitypes.ListCatalogPolicies200JSONResponse{Policies: out}
	})
	return preencodedCatalogResponse{body: body, etag: etag}, nil
}

func (s *server) ListCatalogGraphs(_ context.Context, _ apitypes.ListCatalogGraphsRequestObject) (apitypes.ListCatalogGraphsResponseObject, error) {
	if s.catalog == nil {
		return nil, notBuilt()
	}
	body, etag := s.catCache.graphs.get(func() any {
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
		return apitypes.ListCatalogGraphs200JSONResponse{Graphs: out}
	})
	return preencodedCatalogResponse{body: body, etag: etag}, nil
}

func (s *server) listCatalogPacksCached() apitypes.ListCatalogPacksResponseObject {
	body, etag := s.catCache.packs.get(func() any {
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
		return apitypes.ListCatalogPacks200JSONResponse{Packs: out}
	})
	return preencodedCatalogResponse{body: body, etag: etag}
}
