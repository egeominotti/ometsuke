package bootstrap

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestServeRefusesADataDirectoryInUse starts a second Serve on the data
// directory of a running one: it must fail at once, naming the directory,
// and leave the first serving.
func TestServeRefusesADataDirectoryInUse(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	first := start(t, dir)
	first.entries(t, 11)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := Serve(ctx, Config{DataDir: dir, Replay: fixture}, listen(t), discard, nil)
	if err == nil || !strings.Contains(err.Error(), "another ometsuke") || !strings.Contains(err.Error(), dir) {
		t.Fatalf("second Serve = %v, want a refusal naming the data directory", err)
	}
	if ctx.Err() != nil {
		t.Fatal("the second Serve waited instead of refusing")
	}
	first.entries(t, 11)
}
