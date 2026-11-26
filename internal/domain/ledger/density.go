package ledger

import (
	"fmt"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// Bounds and defaults of a density window.
const (
	DefaultDensityWindow  = 15 * time.Minute
	DefaultDensityBuckets = 30
	MinDensityWindow      = time.Minute
	MaxDensityWindow      = 24 * time.Hour
	MaxDensityBuckets     = 120
)

// DensityWindow is a time range cut into Buckets equal steps. It covers
// From <= at < Until.
type DensityWindow struct {
	From, Until time.Time
	Step        time.Duration
	Buckets     int
}

// NewDensityWindow returns the window of the given length that ends at the
// first step boundary after newest, split into buckets. A zero window or
// count is replaced by its default. The window must lie between
// MinDensityWindow and MaxDensityWindow, buckets between 1 and
// MaxDensityBuckets, and window/buckets must be a whole number of seconds;
// anything else is errs.ErrInvalid.
func NewDensityWindow(newest time.Time, window time.Duration, buckets int) (DensityWindow, error) {
	return densityWindow(newest, window, buckets, true)
}

// NewLiveDensityWindow ends exactly at now so future timestamps cannot enter
// the count and the oldest part of the trailing window stays visible.
func NewLiveDensityWindow(now time.Time, window time.Duration, buckets int) (DensityWindow, error) {
	return densityWindow(now, window, buckets, false)
}

func densityWindow(end time.Time, window time.Duration, buckets int, alignToBucket bool) (DensityWindow, error) {
	if window == 0 {
		window = DefaultDensityWindow
	}
	if buckets == 0 {
		buckets = DefaultDensityBuckets
	}
	if window < MinDensityWindow || window > MaxDensityWindow {
		return DensityWindow{}, fmt.Errorf("window %s outside %s to %s: %w", window, MinDensityWindow, MaxDensityWindow, errs.ErrInvalid)
	}
	if buckets < 1 || buckets > MaxDensityBuckets {
		return DensityWindow{}, fmt.Errorf("buckets %d outside 1 to %d: %w", buckets, MaxDensityBuckets, errs.ErrInvalid)
	}
	step := window / time.Duration(buckets)
	if window%time.Duration(buckets) != 0 || step%time.Second != 0 {
		return DensityWindow{}, fmt.Errorf("window %s in %d buckets is not a whole number of seconds: %w", window, buckets, errs.ErrInvalid)
	}
	until := end.UTC()
	if alignToBucket {
		until = until.Truncate(step).Add(step)
	}
	return DensityWindow{From: until.Add(-window), Until: until, Step: step, Buckets: buckets}, nil
}

// Index returns the bucket that holds at, or false when at is outside the
// window.
func (w DensityWindow) Index(at time.Time) (int, bool) {
	if w.Step <= 0 || at.Before(w.From) || !at.Before(w.Until) {
		return 0, false
	}
	i := int(at.Sub(w.From) / w.Step)
	return i, i < w.Buckets
}

// DensityBucket counts the entries of one step by severity.
type DensityBucket struct {
	Start                       time.Time
	Low, Medium, High, Critical int
}

// Density counts the entries of a window by step and severity.
type Density struct {
	Window  DensityWindow
	Buckets []DensityBucket
	Total   int
}

// NewDensity returns a density of w with every count zero and every Start set.
func NewDensity(w DensityWindow) Density {
	d := Density{Window: w, Buckets: make([]DensityBucket, max(w.Buckets, 0))}
	for i := range d.Buckets {
		d.Buckets[i].Start = w.From.Add(time.Duration(i) * w.Step)
	}
	return d
}

// Add counts n entries of severity s at the instant at. It ignores an instant
// outside the window, an unknown severity and a count below 1.
func (d *Density) Add(at time.Time, s Severity, n int) {
	i, ok := d.Window.Index(at)
	if !ok || n < 1 || i >= len(d.Buckets) {
		return
	}
	b := &d.Buckets[i]
	switch s {
	case SeverityLow:
		b.Low += n
	case SeverityMedium:
		b.Medium += n
	case SeverityHigh:
		b.High += n
	case SeverityCritical:
		b.Critical += n
	default:
		return
	}
	d.Total += n
}
