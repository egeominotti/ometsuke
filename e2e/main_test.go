// Package e2e tests the ometsuke binary as a user would: built from source,
// run as a separate process on a recorded event stream, and checked only over
// HTTP and through its exit status.
package e2e

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// binary is the path of the ometsuke binary TestMain built.
var binary string

func TestMain(m *testing.M) {
	flag.Parse()
	if testing.Short() {
		fmt.Fprintln(os.Stderr, "e2e: skipped in short mode")
		return
	}
	os.Exit(run(m))
}

func run(m *testing.M) int {
	if os.Getenv("OMETSUKE_TEST_DEEPSEEK") == "1" {
		deepSeekTestKey = os.Getenv("DEEPSEEK_API_KEY")
	}
	// The build and unrelated test binaries must never inherit the live key.
	if err := os.Unsetenv("DEEPSEEK_API_KEY"); err != nil {
		fmt.Fprintln(os.Stderr, "e2e: cannot clear the DeepSeek credential")
		return 1
	}
	dir, err := os.MkdirTemp("", "ometsuke-e2e-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "e2e: temp dir:", err)
		return 1
	}
	defer os.RemoveAll(dir)
	root, err := repoRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, "e2e:", err)
		return 1
	}
	binary = filepath.Join(dir, "ometsuke")
	build := exec.Command("go", "build", "-o", binary, "./cmd/ometsuke")
	build.Dir = root
	var out bytes.Buffer
	build.Stdout, build.Stderr = &out, &out
	if err := build.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "e2e: go build: %v\n%s", err, out.String())
		return 1
	}
	// Provider settings for e2e processes must come from the test. Lab
	// socket and metrics variables remain available for monitor-only runs.
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if serviceEnvironment(key) {
			if err := os.Unsetenv(key); err != nil {
				fmt.Fprintln(os.Stderr, "e2e: cannot clear ambient provider settings")
				return 1
			}
		}
	}
	return m.Run()
}

func serviceEnvironment(key string) bool {
	for _, prefix := range []string{"OMETSUKE_LLM_", "ANTHROPIC_", "OPENAI_", "GOOGLE_", "GEMINI_", "OLLAMA_", "TYPESAFE_", "LIQUID_"} {
		if strings.HasPrefix(key, prefix) {
			return true
		}
	}
	return key == "OMETSUKE_JUDGE" || key == "OMETSUKE_CONFIG"
}

// repoRoot walks up from the working directory to the directory with go.mod.
func repoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod above the working directory")
		}
		dir = parent
	}
}
