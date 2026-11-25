package agent_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/agent"
)

// TestWordsAreTheContracts checks the sentences of contract section 2 word
// for word, and that the console's copy, which it shows when the agent's
// state is not connected, is the same.
func TestWordsAreTheContracts(t *testing.T) {
	want := map[string]string{
		agent.NotConnectedTitle:  "Not connected to Tetragon",
		agent.NotConnectedDetail: "Start Ometsuke with -tetragon unix:///var/run/tetragon/tetragon.sock, or connect from the first run screen. Nothing is enforced from here until then.",
		agent.ReplayingTitle:     "This instance replays a recording",
		agent.ReplayingDetail:    "A recording has no kernel behind it, so there is nothing to list, load, switch or measure. Start Ometsuke with -tetragon instead of -replay.",
	}
	console, err := os.ReadFile(filepath.Join("..", "..", "..", "web", "src", "api", "http", "agent.ts"))
	if err != nil {
		t.Fatal(err)
	}
	for got, w := range want {
		if got != w {
			t.Errorf("%q, want %q", got, w)
		}
		if !strings.Contains(string(console), "'"+w+"'") {
			t.Errorf("web/src/api/http/agent.ts does not hold %q", w)
		}
	}
}
