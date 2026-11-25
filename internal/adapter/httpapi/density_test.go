package httpapi_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/apptest"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func densityOf(t *testing.T) ledger.Density {
	t.Helper()
	w, err := ledger.NewDensityWindow(base, time.Hour, 60)
	if err != nil {
		t.Fatal(err)
	}
	d := ledger.NewDensity(w)
	d.Add(base, ledger.SeverityHigh, 2)
	return d
}

func TestGetDensity(t *testing.T) {
	v := &apptest.Viewer{DensityResult: densityOf(t)}
	srv := serve(t, v, nil)

	resp, body := get(t, srv, "/api/v1/density?window_seconds=3600&buckets=60")
	var raw map[string]any
	decode(t, resp, body, http.StatusOK, "application/json", &raw)
	for _, name := range []string{"from", "until", "bucket_seconds", "total", "buckets"} {
		if _, ok := raw[name]; !ok {
			t.Errorf("body has no %q: %s", name, body)
		}
	}
	var d apitypes.Density
	decode(t, resp, body, http.StatusOK, "application/json", &d)
	if d.Total != 2 || d.BucketSeconds != 60 || len(d.Buckets) != 60 {
		t.Errorf("density = total %d, step %d, %d buckets", d.Total, d.BucketSeconds, len(d.Buckets))
	}
	if window, buckets := v.LastDensity(); window != time.Hour || buckets != 60 {
		t.Errorf("viewer got %v and %d, want one hour and 60", window, buckets)
	}
}

func TestGetDensityDefaults(t *testing.T) {
	v := &apptest.Viewer{DensityResult: densityOf(t)}
	srv := serve(t, v, nil)
	resp, body := get(t, srv, "/api/v1/density")
	var d apitypes.Density
	decode(t, resp, body, http.StatusOK, "application/json", &d)
	if window, buckets := v.LastDensity(); window != 0 || buckets != 0 {
		t.Errorf("viewer got %v and %d, want zero and zero", window, buckets)
	}
}

func TestGetDensityNonIntegerIs400(t *testing.T) {
	srv := serve(t, &apptest.Viewer{}, nil)
	for _, query := range []string{"window_seconds=abc", "buckets=many"} {
		resp, body := get(t, srv, "/api/v1/density?"+query)
		problem(t, resp, body, http.StatusBadRequest, "Invalid request")
	}
}

func TestGetDensityInvalidFromDomainIs400(t *testing.T) {
	err := fmt.Errorf("window 10s outside 1m0s to 24h0m0s: %w", errs.ErrInvalid)
	srv := serve(t, &apptest.Viewer{Err: err}, nil)
	resp, body := get(t, srv, "/api/v1/density?window_seconds=10")
	p := problem(t, resp, body, http.StatusBadRequest, "Invalid request")
	if p.Detail == nil || *p.Detail != err.Error() {
		t.Errorf("detail = %v, want %q", p.Detail, err.Error())
	}
}

func TestListContainers(t *testing.T) {
	v := &apptest.Viewer{ContainerList: []ledger.Container{
		{ID: "c1", Name: "web", Image: "nginx:1"},
		{ID: "c2"},
	}}
	srv := serve(t, v, nil)
	resp, body := get(t, srv, "/api/v1/containers")
	var list apitypes.ContainerList
	decode(t, resp, body, http.StatusOK, "application/json", &list)
	if len(list.Containers) != 2 || list.Containers[0].Name != "web" || list.Containers[1].ID != "c2" {
		t.Fatalf("containers = %+v", list.Containers)
	}

	empty := serve(t, &apptest.Viewer{}, nil)
	resp, body = get(t, empty, "/api/v1/containers")
	var raw map[string]json.RawMessage
	decode(t, resp, body, http.StatusOK, "application/json", &raw)
	if string(raw["containers"]) != "[]" {
		t.Errorf("empty list = %s, want containers []", body)
	}
}

func TestGetDensityHugeWindowCannotWrap(t *testing.T) {
	v := &apptest.Viewer{}
	srv := serve(t, v, nil)
	// Seconds times time.Second overflows an int64 of nanoseconds, so a huge
	// number must reach the domain as a window past the maximum, never wrapped.
	resp, _ := get(t, srv, "/api/v1/density?window_seconds=18446744073")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if window, _ := v.LastDensity(); window <= ledger.MaxDensityWindow {
		t.Errorf("viewer got %v, want a window past the maximum", window)
	}
}

// TestGetDensityExplicitZeroIs400: only an absent parameter means the
// default; a zero one is out of the contract's range like any other.
func TestGetDensityExplicitZeroIs400(t *testing.T) {
	for _, query := range []string{"window_seconds=0", "buckets=0", "window_seconds=0&buckets=0"} {
		v := &apptest.Viewer{DensityResult: densityOf(t)}
		srv := serve(t, v, nil)
		resp, body := get(t, srv, "/api/v1/density?"+query)
		problem(t, resp, body, http.StatusBadRequest, "Invalid request")
		if window, buckets := v.LastDensity(); window != 0 || buckets != 0 {
			t.Errorf("%s reached the viewer with %v and %d", query, window, buckets)
		}
	}
}
