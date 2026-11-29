// Package catalog loads Ometsuke's embedded curated TracingPolicy and decision graph templates.
package catalog

import (
	"fmt"
	"io/fs"
	"slices"
	"strings"

	graphcat "github.com/egeominotti/ometsuke/graphs/catalog"
	domaincat "github.com/egeominotti/ometsuke/internal/domain/catalog"
	policycat "github.com/egeominotti/ometsuke/policies"
	"go.yaml.in/yaml/v4"
)

// Store serves the embedded policy, pack and decision graph catalog.
type Store struct {
	policies []domaincat.PolicyTemplate
	packs    []domaincat.PolicyPack
	graphs   []domaincat.GraphTemplate
}

// Load reads and parses every curated policy, pack and graph template embedded in the binary.
func Load() (*Store, error) {
	pols, err := loadPolicies(policycat.FS)
	if err != nil {
		return nil, err
	}
	packs, err := validatePacks(pols)
	if err != nil {
		return nil, err
	}
	gs, err := loadGraphs(graphcat.FS)
	if err != nil {
		return nil, err
	}
	return &Store{policies: pols, packs: packs, graphs: gs}, nil
}

// Policies returns a copy of the curated monitor-first TracingPolicy catalog.
func (s *Store) Policies() []domaincat.PolicyTemplate {
	return slices.Clone(s.policies)
}

// Packs returns a copy of the curated monitor-first policy starter packs.
func (s *Store) Packs() []domaincat.PolicyPack {
	return slices.Clone(s.packs)
}

// Graphs returns a copy of the curated decision graph template catalog.
func (s *Store) Graphs() []domaincat.GraphTemplate {
	return slices.Clone(s.graphs)
}

type policyInfo struct {
	title    string
	category string
	summary  string
}

var policyMetaGroups = []map[string]policyInfo{
	metaKernelHardening,
	metaNetwork,
	metaCredentials,
	metaEscape,
	metaExecution,
	metaPersistence,
	metaIntegrity,
	metaAIAgents,
}

func lookupPolicyMeta(id string) policyInfo {
	for _, group := range policyMetaGroups {
		if info, ok := group[id]; ok {
			return info
		}
	}
	return policyInfo{}
}

func loadPolicies(fsys fs.FS) ([]domaincat.PolicyTemplate, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("read policy catalog: %w", err)
	}
	var out []domaincat.PolicyTemplate
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".yaml") {
			continue
		}
		raw, err := fs.ReadFile(fsys, entry.Name())
		if err != nil {
			return nil, fmt.Errorf("read policy %s: %w", entry.Name(), err)
		}
		var doc struct {
			Metadata struct {
				Name string `yaml:"name"`
			} `yaml:"metadata"`
			Spec struct {
				Options []struct {
					Name  string `yaml:"name"`
					Value string `yaml:"value"`
				} `yaml:"options"`
			} `yaml:"spec"`
		}
		if err := yaml.Unmarshal(raw, &doc); err != nil {
			return nil, fmt.Errorf("parse policy %s: %w", entry.Name(), err)
		}
		id := strings.TrimSuffix(entry.Name(), ".yaml")
		mode := "monitor"
		for _, opt := range doc.Spec.Options {
			if opt.Name == "policy-mode" && opt.Value != "" {
				mode = opt.Value
			}
		}
		meta := lookupPolicyMeta(id)
		title := meta.title
		if title == "" {
			title = doc.Metadata.Name
		}
		category := meta.category
		if category == "" {
			category = "execution"
		}
		out = append(out, domaincat.PolicyTemplate{
			ID:       id,
			Name:     doc.Metadata.Name,
			Title:    title,
			Category: category,
			Summary:  meta.summary,
			Mode:     mode,
			YAML:     string(raw),
		})
	}
	slices.SortFunc(out, func(a, b domaincat.PolicyTemplate) int { return strings.Compare(a.ID, b.ID) })
	return out, nil
}

func loadGraphs(fsys fs.FS) ([]domaincat.GraphTemplate, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("read graph catalog: %w", err)
	}
	var out []domaincat.GraphTemplate
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".yaml") {
			continue
		}
		raw, err := fs.ReadFile(fsys, entry.Name())
		if err != nil {
			return nil, fmt.Errorf("read graph %s: %w", entry.Name(), err)
		}
		var doc struct {
			Graph    string `yaml:"graph"`
			Revision int    `yaml:"revision"`
			About    string `yaml:"about"`
		}
		if err := yaml.Unmarshal(raw, &doc); err != nil {
			return nil, fmt.Errorf("parse graph %s: %w", entry.Name(), err)
		}
		id := strings.TrimSuffix(entry.Name(), ".yaml")
		gm := graphMeta[id]
		title := gm.title
		if title == "" {
			title = doc.Graph
		}
		out = append(out, domaincat.GraphTemplate{
			ID:               id,
			Name:             doc.Graph,
			Title:            title,
			Summary:          doc.About,
			Revision:         doc.Revision,
			RequiredPolicies: slices.Clone(gm.requiredPolicies),
			MitreTechniques:  slices.Clone(gm.mitreTechniques),
			YAML:             string(raw),
		})
	}
	slices.SortFunc(out, func(a, b domaincat.GraphTemplate) int { return strings.Compare(a.ID, b.ID) })
	return out, nil
}
