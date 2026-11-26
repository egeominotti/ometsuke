package e2e

import (
	"path/filepath"
	"testing"
	"time"
)

func TestLiveWatchUsesTheHostClock(t *testing.T) {
	p := start(t, filepath.Join(t.TempDir(), "ledger"))
	p.entries(11, 5*time.Second)
	var fixed, live struct {
		Total int
		Until time.Time
	}
	p.getJSON("/api/v1/density?window_seconds=60", &fixed)
	p.getJSON("/api/v1/density?window_seconds=60&realtime=true", &live)
	if fixed.Total == 0 || live.Total != 0 || time.Since(live.Until).Abs() > 4*time.Second {
		t.Fatalf("fixed total %d, current minute %d ending %s", fixed.Total, live.Total, live.Until)
	}
}
