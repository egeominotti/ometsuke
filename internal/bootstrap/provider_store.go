package bootstrap

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/egeominotti/ometsuke/internal/app/coordination"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/settings"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

type providerRecord struct {
	settings.ProviderUpdate
	InheritModel bool `json:"inherit_model,omitempty"`
}

type providerStore struct {
	uow           port.UnitOfWork
	edits         coordination.Gate // serializes journal recovery, saves and publication
	mu            sync.RWMutex      // protects the applied config and revision for readers
	path          string
	base, current Config
	record        providerRecord
	revision      string
	prepare       func(Config, Config) (func(), error)
}

func openProviderStore(ctx context.Context, base Config, uow port.UnitOfWork) (*providerStore, error) {
	p := &providerStore{path: filepath.Join(base.DataDir, "providers.json"), base: base, current: base, revision: rand.Text(), uow: uow, edits: coordination.NewGate()}
	record, err := p.recoverRecord(ctx)
	if err != nil {
		return nil, err
	}
	if record == nil {
		if base.missingProviderKey != "" {
			return nil, errors.New(base.missingProviderKey)
		}
		return p, nil
	}
	p.record, p.revision = *record, record.Revision
	p.current, err = p.resolveRecord(*record, true)
	if err != nil {
		return nil, fmt.Errorf("read saved provider settings: %w", err)
	}
	return p, nil
}

func (p *providerStore) resolveRecord(record providerRecord, restoring bool) (Config, error) {
	v := record.ProviderUpdate
	if record.InheritModel {
		v.LLM = settings.ModelEdit{Provider: "off"}
	}
	c, err := configuredProviders(p.base, v, p.path, restoring)
	if record.InheritModel {
		c.LLM = p.base.LLM
	}
	return c, err
}

func (p *providerStore) Providers() settings.ProviderView {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return providerView(p.current, p.revision)
}

func (p *providerStore) config() Config {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.current
}

func bindEditedKey(edit *settings.JudgeEdit, last *string, changed, hadKey bool) error {
	edit.BaseURL = strings.TrimSuffix(edit.BaseURL, "/")
	if edit.Key != nil {
		return nil
	}
	if changed {
		if hadKey {
			return invalidProvider("The destination changed. Enter a new key or explicitly clear the previous one.")
		}
		empty := ""
		edit.Key = &empty
	} else {
		edit.Key = last
	}
	return nil
}

func (p *providerStore) SaveProviders(ctx context.Context, edit settings.ProviderUpdate) (settings.ProviderView, error) {
	if err := p.edits.Acquire(ctx); err != nil {
		return settings.ProviderView{}, err
	}
	defer p.edits.Release()
	if err := p.finishProviderCommit(ctx); err != nil {
		return settings.ProviderView{}, errs.Unavailable("Provider settings need recovery", "Check the ledger and data directory and reload the settings.")
	}
	if edit.Revision != p.revision {
		return settings.ProviderView{}, errs.Conflict("Settings changed", "Reload the current provider settings and apply your changes again.")
	}
	cur := p.current
	priorModel := providerView(cur, p.revision).LLM
	inheritModel := (p.record.Revision == "" || p.record.InheritModel) && edit.LLM.Key == nil && edit.LLM.Provider == priorModel.Provider && edit.LLM.Model == priorModel.Model && edit.LLM.Format == priorModel.Format && edit.LLM.BaseURL == priorModel.BaseURL
	model := &edit.LLM
	if model.Provider == "off" {
		*model = settings.ModelEdit{Provider: "off"}
	} else if err := bindEditedKey(&model.JudgeEdit, p.record.LLM.Key, model.Provider != cur.LLM.Provider || strings.TrimSuffix(model.BaseURL, "/") != strings.TrimSuffix(cur.LLM.BaseURL, "/"), cur.LLM.Key.Set()); err != nil {
		return settings.ProviderView{}, err
	}
	if err := bindEditedKey(&edit.Jev, p.record.Jev.Key, strings.TrimSuffix(edit.Jev.BaseURL, "/") != strings.TrimSuffix(cur.TypesafeURL, "/"), cur.TypesafeKey.Set()); err != nil {
		return settings.ProviderView{}, err
	}
	if err := bindEditedKey(&edit.Liquid, p.record.Liquid.Key, strings.TrimSuffix(edit.Liquid.BaseURL, "/") != strings.TrimSuffix(cur.LiquidURL, "/"), cur.LiquidKey.Set()); err != nil {
		return settings.ProviderView{}, err
	}
	record := providerRecord{ProviderUpdate: edit, InheritModel: inheritModel}
	cfg, err := p.resolveRecord(record, false)
	if err != nil {
		return settings.ProviderView{}, err
	}
	apply, err := p.prepare(cur, cfg)
	if err != nil {
		return settings.ProviderView{}, invalidProvider("The selected providers could not be configured. Check their endpoints.")
	}
	if err = ctx.Err(); err != nil {
		return settings.ProviderView{}, err
	}
	record.Revision = rand.Text()
	if err := p.commitRecord(ctx, record, cfg); err != nil {
		return settings.ProviderView{}, err
	}
	p.publish(cfg, record, apply)
	return providerView(cfg, p.revision), nil
}

// Callers hold the edit slot. Readers see the previous applied revision
// throughout file and database I/O, including recovery after a lost commit.
func (p *providerStore) publish(cfg Config, record providerRecord, apply func()) {
	p.mu.Lock()
	defer p.mu.Unlock()
	apply()
	p.current, p.record, p.revision = cfg, record, record.Revision
}

// The sole staging filename is reserved by the data-directory and edit locks.
func writeProviderFile(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return syncParentDir(path)
}

func syncParentDir(path string) error {
	d, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
