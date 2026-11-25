package ledger

import (
	"errors"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func at(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestNewDensityWindow(t *testing.T) {
	newest := at("2026-11-25T14:02:11.483Z")
	for _, c := range []struct {
		name        string
		window      time.Duration
		buckets     int
		from, until string
		step        time.Duration
		wantBuckets int
	}{
		{"defaults", 0, 0, "2026-11-25T13:47:30Z", "2026-11-25T14:02:30Z", 30 * time.Second, 30},
		{"an hour in sixty", time.Hour, 60, "2026-11-25T13:03:00Z", "2026-11-25T14:03:00Z", time.Minute, 60},
	} {
		t.Run(c.name, func(t *testing.T) {
			w, err := NewDensityWindow(newest, c.window, c.buckets)
			if err != nil {
				t.Fatalf("NewDensityWindow: %v", err)
			}
			if !w.From.Equal(at(c.from)) || !w.Until.Equal(at(c.until)) || w.Step != c.step || w.Buckets != c.wantBuckets {
				t.Errorf("window = %+v, want from %s until %s step %s buckets %d", w, c.from, c.until, c.step, c.wantBuckets)
			}
		})
	}
	for _, c := range []struct {
		name    string
		window  time.Duration
		buckets int
	}{
		{"seven buckets of fifteen minutes", 15 * time.Minute, 7},
		{"thirty seconds", 30 * time.Second, 1},
		{"twenty-five hours", 25 * time.Hour, 30},
		{"too many buckets", 15 * time.Minute, 121},
		{"negative window", -time.Minute, 0},
		{"negative count", 0, -1},
	} {
		t.Run(c.name, func(t *testing.T) {
			if _, err := NewDensityWindow(newest, c.window, c.buckets); !errors.Is(err, errs.ErrInvalid) {
				t.Errorf("NewDensityWindow = %v, want ErrInvalid", err)
			}
		})
	}
}

func defaultDensityWindow(t *testing.T) DensityWindow {
	t.Helper()
	w, err := NewDensityWindow(at("2026-11-25T14:02:11.483Z"), 0, 0)
	if err != nil {
		t.Fatalf("NewDensityWindow: %v", err)
	}
	return w
}

func TestDensityWindowIndex(t *testing.T) {
	w := defaultDensityWindow(t)
	for _, c := range []struct {
		at   string
		want int
		ok   bool
	}{
		{"2026-11-25T13:47:30Z", 0, true},
		{"2026-11-25T14:02:29.999Z", 29, true},
		{"2026-11-25T14:02:30Z", 0, false},
		{"2026-11-25T13:47:29.999Z", 0, false},
	} {
		if got, ok := w.Index(at(c.at)); got != c.want || ok != c.ok {
			t.Errorf("Index(%s) = %d, %v; want %d, %v", c.at, got, ok, c.want, c.ok)
		}
	}
}

func TestDensityAdd(t *testing.T) {
	d := NewDensity(defaultDensityWindow(t))
	d.Add(at("2026-11-25T14:02:11Z"), SeverityCritical, 1)
	d.Add(at("2026-11-25T14:02:10Z"), SeverityLow, 7)
	d.Add(at("2026-11-25T14:02:30Z"), SeverityHigh, 3)
	d.Add(at("2026-11-25T13:47:29Z"), SeverityHigh, 3)
	if got := d.Buckets[29]; got.Low != 7 || got.Critical != 1 || got.Medium != 0 || got.High != 0 {
		t.Errorf("bucket 29 = %+v, want low 7 critical 1", got)
	}
	if d.Total != 8 {
		t.Errorf("Total = %d, want 8", d.Total)
	}
	if len(d.Buckets) != 30 || !d.Buckets[0].Start.Equal(d.Window.From) || !d.Buckets[29].Start.Equal(at("2026-11-25T14:02:00Z")) {
		t.Errorf("starts = %v … %v, want %v … 14:02:00Z", d.Buckets[0].Start, d.Buckets[29].Start, d.Window.From)
	}
}
