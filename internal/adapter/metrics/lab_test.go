package metrics_test

import (
	"context"
	"os"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/metrics"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// TestLabMetrics scrapes the lab VM's real Tetragon, whose metrics server
// the lab keeps on: every metered stage is read, the ring buffer has
// received events, and the process cache has its capacity. It is skipped
// unless OMETSUKE_LAB_TETRAGON_METRICS names the URL.
func TestLabMetrics(t *testing.T) {
	url := os.Getenv("OMETSUKE_LAB_TETRAGON_METRICS")
	if url == "" {
		t.Skip("set OMETSUKE_LAB_TETRAGON_METRICS to the lab agent's metrics, such as http://localhost:2112/metrics")
	}
	m, err := metrics.New(url, nil)
	if err != nil {
		t.Fatal(err)
	}
	l, err := m.Loss(context.Background())
	if err != nil {
		t.Fatalf("Loss: %v", err)
	}
	t.Logf("loss: %+v", l)
	if len(l.Readings) != len(health.MeteredStages()) {
		t.Fatalf("Readings = %+v, want every metered stage", l.Readings)
	}
	if r, _ := l.Reading(health.StageRingBuffer); r.Passed == 0 {
		t.Errorf("the ring buffer received nothing: %+v", r)
	}
	if r, _ := l.Reading(health.StageAgentQueue); r.Passed == 0 {
		t.Errorf("the agent queue received nothing: %+v", r)
	}
	if l.Cache.Capacity == 0 || l.Cache.Size == 0 {
		t.Errorf("Cache = %+v, want a size and a capacity", l.Cache)
	}
}
