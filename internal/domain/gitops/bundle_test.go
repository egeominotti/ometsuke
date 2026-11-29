package gitops_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/gitops"
)

func TestBuildBundleGeneratesKustomizeArgoAndFlux(t *testing.T) {
	b, err := gitops.BuildBundle(time.Now().UTC(), gitops.Request{
		Cluster:   "prod-eu",
		Namespace: "tetragon",
		PackID:    "ai-agent-runtime-guard",
		Policies: []gitops.PolicySpec{
			{ID: "ai-agent-credential-read", Name: "ometsuke-ai-agent-credential-read", YAML: "apiVersion: cilium.io/v1alpha1\nkind: TracingPolicy\n"},
		},
	})
	if err != nil {
		t.Fatalf("BuildBundle: %v", err)
	}
	if b.PolicyCount != 1 || len(b.Files) != 4 {
		t.Fatalf("unexpected bundle counts: policies=%d files=%d", b.PolicyCount, len(b.Files))
	}
	foundArgo := false
	for _, f := range b.Files {
		if f.Path == "argocd-application.yaml" && strings.Contains(f.Body, "ometsuke-policies-prod-eu") {
			foundArgo = true
		}
		if len(f.SHA256) != 64 {
			t.Fatalf("invalid sha256 for %s", f.Path)
		}
	}
	if !foundArgo {
		t.Fatal("missing argocd-application.yaml")
	}
}
