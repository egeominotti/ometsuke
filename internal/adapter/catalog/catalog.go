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

// Store serves the embedded policy and decision graph catalog.
type Store struct {
	policies []domaincat.PolicyTemplate
	graphs   []domaincat.GraphTemplate
}

// Load reads and parses every curated policy and graph template embedded in the binary.
func Load() (*Store, error) {
	pols, err := loadPolicies(policycat.FS)
	if err != nil {
		return nil, err
	}
	gs, err := loadGraphs(graphcat.FS)
	if err != nil {
		return nil, err
	}
	return &Store{policies: pols, graphs: gs}, nil
}

// Policies returns a copy of the curated monitor-first TracingPolicy catalog.
func (s *Store) Policies() []domaincat.PolicyTemplate {
	return slices.Clone(s.policies)
}

// Graphs returns a copy of the curated decision graph template catalog.
func (s *Store) Graphs() []domaincat.GraphTemplate {
	return slices.Clone(s.graphs)
}

var policyMeta = map[string][2]string{
	"anomalous-egress": {"Anomalous egress", "Observes outbound TCP connections started by executables under /tmp, /var/tmp or /dev/shm."},
	"container-escape": {"Container escape vectors", "Observes file opens on container runtime sockets, kernel core_pattern and host cron tables."},
	"credential-theft": {"Credential file access", "Observes reads of /etc/shadow, /etc/gshadow, root SSH keys and Kubernetes service account tokens."},
	"crypto-miner":     {"Crypto-mining stratum ports", "Observes outbound TCP connections to common mining pool ports (3333, 4444, 5555, 14433, 14444)."},
	"reverse-shell":    {"Reverse shell connections", "Observes outbound TCP connections opened by shells, Python or network relay utilities."},
}

var graphTitles = map[string]string{
	"anomalous-egress": "Anomalous egress",
	"container-escape": "Container escape",
	"credential-theft": "Credential theft",
	"reverse-shell":    "Reverse shell",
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
		meta := policyMeta[id]
		title := meta[0]
		if title == "" {
			title = doc.Metadata.Name
		}
		out = append(out, domaincat.PolicyTemplate{
			ID:      id,
			Name:    doc.Metadata.Name,
			Title:   title,
			Summary: meta[1],
			Mode:    mode,
			YAML:    string(raw),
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
		title := graphTitles[id]
		if title == "" {
			title = doc.Graph
		}
		out = append(out, domaincat.GraphTemplate{
			ID:       id,
			Name:     doc.Graph,
			Title:    title,
			Summary:  doc.About,
			Revision: doc.Revision,
			YAML:     string(raw),
		})
	}
	slices.SortFunc(out, func(a, b domaincat.GraphTemplate) int { return strings.Compare(a.ID, b.ID) })
	return out, nil
}
