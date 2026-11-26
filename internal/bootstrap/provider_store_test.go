package bootstrap

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/app/settings"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func providerFixture(t *testing.T) (*providerStore, settings.ProviderUpdate) {
	t.Helper()
	cfg, err := parse(nil, map[string]string{"TYPESAFE_API_KEY": "from-environment"})
	if err != nil {
		t.Fatal(err)
	}
	cfg.DataDir = t.TempDir()
	p, err := openProviderStore(t.Context(), cfg, porttest.NewStore())
	if err != nil {
		t.Fatal(err)
	}
	p.prepare = func(a, b Config) (func(), error) { return func() {}, nil }
	v := p.Providers()
	return p, settings.ProviderUpdate{Revision: v.Revision, Judge: v.Judge, BudgetUSD: v.BudgetUSD, WhenOut: v.WhenOut,
		LLM: settings.ModelEdit{Provider: v.LLM.Provider, Model: v.LLM.Model, Format: v.LLM.Format, JudgeEdit: settings.JudgeEdit{BaseURL: v.LLM.BaseURL}},
		Jev: settings.JudgeEdit{BaseURL: v.Jev.BaseURL}, Liquid: settings.JudgeEdit{BaseURL: v.Liquid.BaseURL}}
}

func TestProviderKeysStayAtTheirConfiguredDestination(t *testing.T) {
	p, u := providerFixture(t)
	u.Jev.BaseURL = "https://different.example"
	if _, err := p.SaveProviders(t.Context(), u); !errors.Is(err, errs.ErrInvalid) {
		t.Fatal("retained a startup credential across endpoint changes")
	}
	u.Jev.BaseURL = p.base.TypesafeURL
	v, err := p.SaveProviders(t.Context(), u)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(p.path)
	if err != nil || bytes.Contains(raw, []byte("from-environment")) {
		t.Fatal("copied an inherited key into the settings file")
	}
	rotated := p.base
	rotated.TypesafeKey = newSecret("rotated", "the environment")
	r, err := openProviderStore(t.Context(), rotated, p.uow)
	if err != nil || r.current.TypesafeKey.Reveal() != "rotated" {
		t.Fatal("failed to follow rotation of inherited key")
	}
	rotated.TypesafeURL = "https://different.example"
	r, err = openProviderStore(t.Context(), rotated, p.uow)
	if err != nil || r.current.TypesafeKey.Set() {
		t.Fatal("forwarded new startup key to an old dashboard endpoint")
	}
	u.Revision = v.Revision
	u.Judge = "none"
	empty := ""
	u.Jev.Key = &empty
	if _, err = p.SaveProviders(t.Context(), u); err != nil {
		t.Fatal(err)
	}
	r, err = openProviderStore(t.Context(), p.base, p.uow)
	if err != nil || r.current.TypesafeKey.Set() {
		t.Fatal("cleared key returned on restart")
	}
}

func TestProviderEditsAreAtomicAndRejectStaleRevisions(t *testing.T) {
	p, u := providerFixture(t)
	var ok, conflict atomic.Int32
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			_, err := p.SaveProviders(t.Context(), u)
			if err == nil {
				ok.Add(1)
			} else if errors.Is(err, errs.ErrConflict) {
				conflict.Add(1)
			}
		})
	}
	wg.Wait()
	if ok.Load() != 1 || conflict.Load() != 7 {
		t.Fatalf("saved %d, stale %d", ok.Load(), conflict.Load())
	}
	v := p.Providers()
	u.Revision = v.Revision
	u.BudgetUSD = "3.00"
	p.prepare = func(a, b Config) (func(), error) { return func() { t.Error("applied a failed save") }, nil }
	p.path = filepath.Join(p.base.DataDir, "missing", "providers.json")
	if _, err := p.SaveProviders(t.Context(), u); !errors.Is(err, errs.ErrUnavailable) || p.Providers() != v {
		t.Fatal("failed save changed the active revision or settings")
	}
}

func TestProviderStoreRejectsPublicOrLinkedCredentialFiles(t *testing.T) {
	p, _ := providerFixture(t)
	other := filepath.Join(t.TempDir(), "test.json")
	if err := os.WriteFile(other, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, p.path); err != nil {
		t.Fatal(err)
	}
	if _, err := openProviderStore(t.Context(), p.base, p.uow); err == nil {
		t.Fatal("accepted a symlink")
	}
	if err := os.Remove(p.path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.path, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(p.path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := openProviderStore(t.Context(), p.base, p.uow); err == nil {
		t.Fatal("accepted public permissions")
	}
}

func TestBudgetEditKeepsTheStartupModelBehavior(t *testing.T) {
	for _, tc := range []struct {
		name string
		env  map[string]string
	}{
		{"inactive local endpoint", map[string]string{"ANTHROPIC_BASE_URL": "http://localhost:18080"}},
		{"legacy authenticated endpoint", map[string]string{"ANTHROPIC_API_KEY": "sdk-key"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := parse(nil, tc.env)
			if err != nil {
				t.Fatal(err)
			}
			cfg.DataDir = t.TempDir()
			uow := porttest.NewStore()
			p, err := openProviderStore(t.Context(), cfg, uow)
			if err != nil {
				t.Fatal(err)
			}
			p.prepare = func(a, b Config) (func(), error) { return func() {}, nil }
			v := p.Providers()
			u := settings.ProviderUpdate{Revision: v.Revision, Judge: v.Judge, BudgetUSD: "2.50", WhenOut: "person",
				LLM: settings.ModelEdit{Provider: v.LLM.Provider, Model: v.LLM.Model, Format: v.LLM.Format, JudgeEdit: settings.JudgeEdit{BaseURL: v.LLM.BaseURL}},
				Jev: settings.JudgeEdit{BaseURL: v.Jev.BaseURL}, Liquid: settings.JudgeEdit{BaseURL: v.Liquid.BaseURL}}
			if _, err := p.SaveProviders(t.Context(), u); err != nil {
				t.Fatal(err)
			}
			r, err := openProviderStore(t.Context(), cfg, uow)
			if err != nil || p.current.LLM != cfg.LLM || r.current.LLM != cfg.LLM {
				t.Fatal("a budget-only edit changed the model configuration")
			}
		})
	}
}

func TestPendingProviderFilesFollowTheirAuditCommit(t *testing.T) {
	p, u := providerFixture(t)
	if _, err := p.SaveProviders(t.Context(), u); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(p.path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(p.path, p.path+".pending"); err != nil {
		t.Fatal(err)
	}
	r, err := openProviderStore(t.Context(), p.base, p.uow)
	if err != nil || r.record.Revision != p.record.Revision {
		t.Fatal("lost the committed settings after an interrupted promotion")
	}
	var next providerRecord
	if err := json.Unmarshal(raw, &next); err != nil {
		t.Fatal(err)
	}
	next.Revision = "never-committed"
	next.BudgetUSD = "66.00"
	raw, err = json.Marshal(next)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.path+".pending", raw, 0600); err != nil {
		t.Fatal(err)
	}
	r, err = openProviderStore(t.Context(), p.base, p.uow)
	if err != nil || r.record.Revision == next.Revision {
		t.Fatal("applied a draft without an audit commit")
	}
}
