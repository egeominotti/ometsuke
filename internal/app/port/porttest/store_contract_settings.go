package porttest

import (
	"context"
	"errors"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// settingsCases are the contract's cases for the SettingsRepository.
var settingsCases = []struct {
	name string
	run  func(*testing.T, port.UnitOfWork)
}{
	{"SettingsPutThenGet", settingsPutThenGet},
	{"SettingsMissingIsNotFound", settingsMissingIsNotFound},
	{"SettingsPutReplaces", settingsPutReplaces},
	{"SettingsPutInsideReadFails", settingsPutInsideReadFails},
}

// getSetting reads key in a Read.
func getSetting(t *testing.T, u port.UnitOfWork, key string) (string, error) {
	t.Helper()
	ctx := context.Background()
	var v string
	err := u.Read(ctx, func(r port.Repos) (err error) {
		v, err = r.Settings().Get(ctx, key)
		return err
	})
	return v, err
}

func putSetting(t *testing.T, u port.UnitOfWork, key, value string) {
	t.Helper()
	do(t, u, func(ctx context.Context, r port.Repos) error { return r.Settings().Put(ctx, key, value) })
}

func settingsPutThenGet(t *testing.T, u port.UnitOfWork) {
	putSetting(t, u, "tetragon.socket", "unix:///var/run/tetragon/tetragon.sock")
	putSetting(t, u, "other", "x")
	if v, err := getSetting(t, u, "tetragon.socket"); err != nil || v != "unix:///var/run/tetragon/tetragon.sock" {
		t.Errorf("Get = %q, %v; want the socket that was put", v, err)
	}
}

func settingsMissingIsNotFound(t *testing.T, u port.UnitOfWork) {
	if v, err := getSetting(t, u, "tetragon.socket"); !errors.Is(err, errs.ErrNotFound) || v != "" {
		t.Errorf("Get of a missing key = %q, %v; want errs.ErrNotFound", v, err)
	}
}

func settingsPutReplaces(t *testing.T, u port.UnitOfWork) {
	putSetting(t, u, "tetragon.socket", "unix:///a.sock")
	putSetting(t, u, "tetragon.socket", "unix:///b.sock")
	if v, err := getSetting(t, u, "tetragon.socket"); err != nil || v != "unix:///b.sock" {
		t.Errorf("Get after a second Put = %q, %v; want the second value", v, err)
	}
}

func settingsPutInsideReadFails(t *testing.T, u port.UnitOfWork) {
	ctx := context.Background()
	err := u.Read(ctx, func(r port.Repos) error { return r.Settings().Put(ctx, "k", "v") })
	if err == nil {
		t.Fatal("a Put inside a Read succeeded")
	}
	if _, err := getSetting(t, u, "k"); !errors.Is(err, errs.ErrNotFound) {
		t.Errorf("the Put inside a Read was kept: %v", err)
	}
}
