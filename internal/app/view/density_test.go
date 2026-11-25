package view_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/app/view"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestDensityEndsAtNewestEntry(t *testing.T) {
	uow := porttest.NewStore()
	at := func(h, m, s, ms int) time.Time { return time.Date(2026, 11, 25, h, m, s, ms*1e6, time.UTC) }
	es := []ledger.Entry{
		porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "a", Binary: "/bin/a", At: at(14, 2, 11, 483)}),
		porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "b", Binary: "/bin/b", At: at(13, 58, 2, 330)}),
	}
	err := uow.Do(context.Background(), func(r port.Repos) error {
		return porttest.AddEntries(context.Background(), r.Entries(), es...)
	})
	if err != nil {
		t.Fatal(err)
	}

	d, err := view.New(uow).Density(context.Background(), 0, 0)
	if err != nil {
		t.Fatalf("Density: %v", err)
	}
	if want := at(14, 2, 30, 0); !d.Window.Until.Equal(want) {
		t.Errorf("until = %v, want %v", d.Window.Until, want)
	}
	if d.Total != 2 || len(d.Buckets) != 30 {
		t.Errorf("total = %d, buckets = %d, want 2 and 30", d.Total, len(d.Buckets))
	}
}

func TestDensityOfEmptyLedgerEndsNow(t *testing.T) {
	started := time.Now()
	d, err := view.New(porttest.NewStore()).Density(context.Background(), 0, 0)
	if err != nil {
		t.Fatalf("Density: %v", err)
	}
	if d.Total != 0 || len(d.Buckets) != 30 {
		t.Errorf("total = %d, buckets = %d, want 0 and 30", d.Total, len(d.Buckets))
	}
	if d.Window.Until.Before(started) {
		t.Errorf("until = %v, before the test started at %v", d.Window.Until, started)
	}
}

func TestDensityRejectsBadWindow(t *testing.T) {
	_, err := view.New(porttest.NewStore()).Density(context.Background(), 15*time.Minute, 7)
	if !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("err = %v, want ErrInvalid", err)
	}
}

func TestContainersComeFromTheStore(t *testing.T) {
	uow := porttest.NewStore()
	err := uow.Do(context.Background(), func(r port.Repos) error {
		if err := r.Containers().Put(context.Background(), ledger.Container{ID: "b", Name: "web", Image: "nginx:1"}); err != nil {
			return err
		}
		return r.Containers().Put(context.Background(), ledger.Container{ID: "a", Name: "api", Image: "shop:1"})
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := view.New(uow).Containers(context.Background())
	if err != nil {
		t.Fatalf("Containers: %v", err)
	}
	if len(got) != 2 || got[0].Name != "api" || got[1].Name != "web" {
		t.Fatalf("containers = %+v, want api then web", got)
	}
}
