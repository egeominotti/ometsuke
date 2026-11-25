package apitypes_test

import (
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestFromDensity(t *testing.T) {
	zone := time.FixedZone("plus2", 2*3600)
	w, err := ledger.NewDensityWindow(time.Date(2026, 11, 25, 16, 2, 11, 0, zone), 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	d := ledger.NewDensity(w)
	d.Add(time.Date(2026, 11, 25, 14, 2, 11, 0, time.UTC), ledger.SeverityCritical, 3)

	got := apitypes.FromDensity(d)
	if got.BucketSeconds != 30 || got.Total != 3 || len(got.Buckets) != 30 {
		t.Fatalf("density = %+v", got)
	}
	if got.From.Location() != time.UTC || got.Until.Location() != time.UTC {
		t.Errorf("from %v and until %v are not UTC", got.From, got.Until)
	}
	if want := time.Date(2026, 11, 25, 13, 47, 30, 0, time.UTC); !got.From.Equal(want) {
		t.Errorf("from = %v, want %v", got.From, want)
	}
	if want := time.Date(2026, 11, 25, 14, 2, 30, 0, time.UTC); !got.Until.Equal(want) {
		t.Errorf("until = %v, want %v", got.Until, want)
	}
	last := got.Buckets[29]
	if last.Critical != 3 || last.Start.Location() != time.UTC || !last.Start.Equal(w.Until.Add(-30*time.Second)) {
		t.Errorf("last bucket = %+v", last)
	}

	empty := apitypes.FromDensity(ledger.Density{})
	if empty.Buckets == nil {
		t.Error("buckets of an empty density is nil, want empty")
	}
}

func TestFromContainersIsNeverNull(t *testing.T) {
	if got := fields(t, apitypes.FromContainers(nil))["containers"]; got != "[]" {
		t.Errorf("containers = %s, want []", got)
	}
	got := apitypes.FromContainers([]ledger.Container{{ID: "c1", Name: "web", Image: "nginx:1"}})
	if len(got.Containers) != 1 || got.Containers[0].ID != "c1" || got.Containers[0].Name != "web" || got.Containers[0].Image != "nginx:1" {
		t.Errorf("containers = %+v", got.Containers)
	}
}
