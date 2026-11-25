package spend_test

import (
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/spend"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
)

func TestPrices(t *testing.T) {
	captureLog(t)
	p := spend.DefaultPrices()
	if got := p.Judge("jev"); got != (budget.Price{InputPerMTok: 42_000}) {
		t.Errorf("jev = %+v", got)
	}
	if got := p.Judge("liquid"); got != (budget.Price{InputPerMTok: 42_000}) {
		t.Errorf("liquid = %+v", got)
	}
	if got := p.Model("claude-opus-5-5"); got != (budget.Price{InputPerMTok: 4_000_000, OutputPerMTok: 20_000_000}) {
		t.Errorf("opus = %+v", got)
	}
	if got := p.Model("claude-sonnet-5-5"); got != (budget.Price{InputPerMTok: 2_000_000, OutputPerMTok: 10_000_000}) {
		t.Errorf("sonnet = %+v", got)
	}
	if got := p.Model("claude-unknown-9"); got != p.Model("claude-opus-5-5") {
		t.Errorf("an unknown model = %+v, want the dearest", got)
	}
	if got := p.Judge("other"); got != (budget.Price{InputPerMTok: 42_000}) {
		t.Errorf("an unknown judge = %+v, want the dearest judge", got)
	}
	mixed := spend.Prices{Models: map[string]budget.Price{"a": {InputPerMTok: 5, OutputPerMTok: 1}, "b": {InputPerMTok: 1, OutputPerMTok: 9}}}
	if got := mixed.Model("c"); got != (budget.Price{InputPerMTok: 5, OutputPerMTok: 9}) {
		t.Errorf("an unknown model among mixed prices = %+v, want the dearest of each", got)
	}
	if got := (spend.Prices{Judges: map[string]budget.Price{"j": {InputPerMTok: 3}}}).Model("m"); got != (budget.Price{InputPerMTok: 3}) {
		t.Errorf("an unknown model with no model prices = %+v, want the dearest of any", got)
	}
}

func TestAnUnknownPriceIsLoggedOnce(t *testing.T) {
	buf := captureLog(t)
	p := spend.DefaultPrices()
	name := fmt.Sprintf("claude-logged-once-%d", time.Now().UnixNano()) // the record of what was logged lasts the process
	for range 3 {
		p.Model(name)
	}
	p.Model("claude-opus-5-5")
	if n := strings.Count(buf.String(), name); n != 1 {
		t.Errorf("the unknown model was logged %d times, want once:\n%s", n, buf.String())
	}
	if strings.Contains(buf.String(), "claude-opus-5-5") {
		t.Errorf("a known model was logged:\n%s", buf.String())
	}
}

// captureLog sends the default logger to a buffer until the test ends.
func captureLog(t *testing.T) *safeBuffer {
	t.Helper()
	buf := &safeBuffer{}
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(buf, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	return buf
}

type safeBuffer struct {
	mu sync.Mutex
	b  strings.Builder
}

func (s *safeBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *safeBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}
