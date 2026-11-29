// Package gitops generates deterministic ArgoCD, Flux, and Kustomize manifest
// bundles for monitor-first Tetragon TracingPolicies managed by Ometsuke.
package gitops

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

var safeDNS = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

// PolicySpec supplies one validated monitor-first TracingPolicy YAML.
type PolicySpec struct {
	ID   string
	Name string
	YAML string
}

// Request configures a GitOps export bundle.
type Request struct {
	Cluster   string
	Namespace string
	RepoURL   string
	PackID    string
	Policies  []PolicySpec
}

// File is one generated manifest file inside a GitOps bundle.
type File struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Body   string `json:"body"`
}

// Bundle contains deterministic Kustomize, ArgoCD, Flux, and TracingPolicy files.
type Bundle struct {
	GeneratedAt time.Time `json:"generated_at"`
	Cluster     string    `json:"cluster"`
	Namespace   string    `json:"namespace"`
	PackID      string    `json:"pack_id,omitempty"`
	PolicyCount int       `json:"policy_count"`
	Files       []File    `json:"files"`
}

// BuildBundle constructs a deterministic, monitor-first GitOps manifest bundle.
func BuildBundle(now time.Time, req Request) (Bundle, error) {
	cluster := strings.ToLower(strings.TrimSpace(req.Cluster))
	if cluster == "" {
		cluster = "prod-k8s"
	}
	ns := strings.ToLower(strings.TrimSpace(req.Namespace))
	if ns == "" {
		ns = "tetragon"
	}
	if !safeDNS.MatchString(cluster) || !safeDNS.MatchString(ns) {
		return Bundle{}, errs.Invalid("Invalid cluster or namespace", "Cluster and namespace must be valid lowercase DNS labels.")
	}
	if len(req.Policies) == 0 {
		return Bundle{}, errs.Invalid("No policies selected", "Select at least one policy or starter pack for GitOps export.")
	}
	repoURL := strings.TrimSpace(req.RepoURL)
	if repoURL == "" {
		repoURL = "https://github.com/org/ometsuke-gitops.git"
	}

	sorted := slices.Clone(req.Policies)
	slices.SortFunc(sorted, func(a, b PolicySpec) int { return strings.Compare(a.ID, b.ID) })

	files := make([]File, 0, len(sorted)+3)
	var resources []string
	for _, p := range sorted {
		rel := fmt.Sprintf("policies/%s.yaml", p.ID)
		resources = append(resources, rel)
		files = append(files, makeFile(rel, ensureHeaderComment(p)))
	}

	var kust strings.Builder
	kust.WriteString("apiVersion: kustomize.config.k8s.io/v1beta1\nkind: Kustomization\n")
	fmt.Fprintf(&kust, "namespace: %s\n", ns)
	kust.WriteString("commonLabels:\n  app.kubernetes.io/managed-by: ometsuke\n")
	fmt.Fprintf(&kust, "  ometsuke.io/cluster: %s\n", cluster)
	kust.WriteString("resources:\n")
	for _, r := range resources {
		fmt.Fprintf(&kust, "  - %s\n", r)
	}
	files = append(files, makeFile("kustomization.yaml", kust.String()))

	argo := fmt.Sprintf(`apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: ometsuke-policies-%s
  namespace: argocd
spec:
  project: default
  source:
    repoURL: %q
    targetRevision: main
    path: clusters/%s/ometsuke
  destination:
    server: https://kubernetes.default.svc
    namespace: %s
  syncPolicy:
    syncOptions:
      - CreateNamespace=true
`, cluster, repoURL, cluster, ns)
	files = append(files, makeFile("argocd-application.yaml", argo))

	flux := fmt.Sprintf(`apiVersion: kustomize.toolkit.fluxcd.io/v1
kind: Kustomization
metadata:
  name: ometsuke-policies-%s
  namespace: flux-system
spec:
  interval: 5m
  path: ./clusters/%s/ometsuke
  prune: false
  targetNamespace: %s
  sourceRef:
    kind: GitRepository
    name: ometsuke-gitops
`, cluster, cluster, ns)
	files = append(files, makeFile("flux-kustomization.yaml", flux))

	return Bundle{
		GeneratedAt: now.UTC(),
		Cluster:     cluster,
		Namespace:   ns,
		PackID:      req.PackID,
		PolicyCount: len(sorted),
		Files:       files,
	}, nil
}

func makeFile(p, body string) File {
	sum := sha256.Sum256([]byte(body))
	return File{Path: p, SHA256: hex.EncodeToString(sum[:]), Body: body}
}

func ensureHeaderComment(p PolicySpec) string {
	sum := sha256.Sum256([]byte(p.YAML))
	return fmt.Sprintf("# Managed by Ometsuke GitOps (monitor-first) · policy=%s · sha256=%s\n%s",
		p.Name, hex.EncodeToString(sum[:12]), strings.TrimLeft(p.YAML, "\n"))
}
