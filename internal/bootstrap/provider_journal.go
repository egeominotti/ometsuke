package bootstrap

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

const providerRevisionKey = "provider_settings_revision"

// A file is only a reason to defer a missing-key error. The journal verifies
// its owner, contents and committed revision before it can override startup.
func mayRestoreProviders(read FileReader, dir string) bool {
	for _, name := range []string{"providers.json", "providers.json.pending"} {
		if mode, _, err := read(filepath.Join(dir, name)); err == nil && mode.IsRegular() && mode.Perm()&0077 == 0 {
			return true
		}
	}
	return false
}

func readProviderRecord(path string) (*providerRecord, error) {
	mode, data, err := ReadLocalFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil || !mode.IsRegular() || mode.Perm()&0077 != 0 {
		return nil, fmt.Errorf("read %s: an owner-only regular file is required", path)
	}
	var r providerRecord
	if json.Unmarshal(data, &r) != nil || r.Revision == "" {
		return nil, fmt.Errorf("invalid provider settings file %s", path)
	}
	return &r, nil
}

// SQLite commits the audit entry and the identity of a private file together.
// On restart, only the file named by that committed revision can become active.
func (p *providerStore) recoverRecord(ctx context.Context) (*providerRecord, error) {
	var revision string
	err := p.uow.Read(ctx, func(repos port.Repos) error {
		v, err := repos.Settings().Get(ctx, providerRevisionKey)
		if errors.Is(err, errs.ErrNotFound) {
			return nil
		}
		revision = v
		return err
	})
	if err != nil {
		return nil, err
	}
	nextPath := p.path + ".pending"
	active, err := readProviderRecord(p.path)
	if err != nil {
		return nil, err
	}
	if (active == nil && revision == "") || (active != nil && active.Revision == revision) {
		// A pending write can be partial if the previous process stopped
		// before fsync. Its bytes never take precedence over the ledger.
		if err := os.Remove(nextPath); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		return active, nil
	}
	next, err := readProviderRecord(nextPath)
	if err != nil {
		return nil, err
	}
	if next == nil || next.Revision != revision {
		return nil, fmt.Errorf("provider settings do not match their committed revision")
	}
	if err := promoteProviderFile(nextPath, p.path); err != nil {
		return nil, err
	}
	return next, nil
}

func promoteProviderFile(staged, active string) error {
	if err := os.Rename(staged, active); err != nil {
		return err
	}
	return syncProviderDir(active)
}

// Reconcile the running clients as well as both files after an ambiguous
// database commit, before comparing the next form's revision.
func (p *providerStore) finishProviderCommit(ctx context.Context) error {
	// A rename can succeed before the directory sync fails. The committed
	// revision remains authoritative even when the staging name is gone.
	rec, err := p.recoverRecord(ctx)
	if err != nil || rec == nil || rec.Revision == p.record.Revision {
		return err
	}
	c, err := p.resolveRecord(*rec, true)
	if err != nil {
		return err
	}
	apply, err := p.prepare(p.current, c)
	if err != nil {
		return err
	}
	apply()
	p.current, p.record, p.revision = c, *rec, rec.Revision
	return nil
}

func (p *providerStore) commitRecord(ctx context.Context, record providerRecord, cfg Config) error {
	data, err := json.Marshal(record)
	if err != nil || len(data) > maxConfigFile {
		return invalidProvider("The provider settings exceed the storage limit. Shorten the credential or endpoint values.")
	}
	stage := p.path + ".pending"
	if err := writeProviderFile(stage, data); err != nil {
		return errs.Unavailable("Provider settings could not be saved", "Check free space and permissions on the data directory.")
	}
	item := audit.ProviderChange(time.Now().UTC(), cfg.Operator, changedProviders(p.current, cfg))
	err = p.uow.Do(ctx, func(r port.Repos) error {
		if _, err := r.Audit().Append(ctx, item); err != nil {
			return err
		}
		return r.Settings().Put(ctx, providerRevisionKey, record.Revision)
	})
	if err != nil {
		// Some stores can report a timeout after a durable commit. Consult
		// its marker before returning a refusal or keeping the new clients.
		check, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		confirmed, readErr := p.recoverRecord(check)
		if readErr == nil && confirmed != nil && confirmed.Revision == record.Revision {
			return nil
		}
		return errs.Unavailable("The provider settings audit could not be committed", "Check the ledger storage and reload the settings.")
	}
	if err := promoteProviderFile(stage, p.path); err != nil {
		slog.Warn("provider settings committed; private file promotion will be retried")
	}
	return nil
}

func changedProviders(old, next Config) string {
	var groups []string
	a, b := providerView(old, ""), providerView(next, "")
	if a.LLM != b.LLM || old.LLM.Key.Reveal() != next.LLM.Key.Reveal() {
		groups = append(groups, "Language model")
	}
	if a.Jev != b.Jev || old.TypesafeKey.Reveal() != next.TypesafeKey.Reveal() {
		groups = append(groups, "jev")
	}
	if a.Liquid != b.Liquid || old.LiquidKey.Reveal() != next.LiquidKey.Reveal() {
		groups = append(groups, "Liquid AI")
	}
	if a.Judge != b.Judge {
		groups = append(groups, "Active judge")
	}
	if a.BudgetUSD != b.BudgetUSD || a.WhenOut != b.WhenOut {
		groups = append(groups, "Daily budget")
	}
	if len(groups) == 0 {
		return "Provider settings"
	}
	return strings.Join(groups, ", ")
}
