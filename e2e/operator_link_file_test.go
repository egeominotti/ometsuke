package e2e

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPrivateOperatorLinkRotatesAfterCrash(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	path := filepath.Join(dir, "operator.url")
	t.Setenv("OMETSUKE_OPERATOR_LINK", "file")
	startPrivate := func() (*proc, string) {
		t.Helper()
		p := start(t, dir)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0o600 {
			t.Fatal("the operator link must be a private regular file")
		}
		key, ok := strings.CutPrefix(strings.TrimSpace(string(data)), p.base+"/#k=")
		if !ok || key == "" || strings.Contains(p.stderr.String(), "#k=") {
			t.Fatal("expected the operator URL exclusively in its private file")
		}
		return p, key
	}
	check := func(p *proc, key string, want int) {
		t.Helper()
		code, _ := p.post("/api/v1/session", map[string]string{"Origin": p.base, "Ometsuke-Token": key, "Content-Type": "application/json"})
		if code != want {
			t.Fatalf("session validation returned %d, want %d", code, want)
		}
	}
	first, old := startPrivate()
	check(first, old, http.StatusNoContent)
	if err := first.cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	<-first.exited
	second, current := startPrivate()
	check(second, old, http.StatusForbidden)
	check(second, current, http.StatusNoContent)
	if err := second.stop(5 * time.Second); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("the operator link remained after shutdown")
	}
}

func TestPrivateOperatorLinkRefusesOccupiedPathAndSharedDirectory(t *testing.T) {
	for _, kind := range []string{"shared", "file", "symlink"} {
		t.Run(kind, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "state")
			if err := os.Mkdir(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, "operator.url")
			if kind == "shared" {
				if err := os.Chmod(dir, 0o755); err != nil {
					t.Fatal(err)
				}
			} else {
				if kind == "symlink" {
					target := filepath.Join(t.TempDir(), "unrelated")
					if err := os.Symlink(target, path); err != nil {
						t.Fatal(err)
					}
					path = target
				}
				if err := os.WriteFile(path, []byte("existing content"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			p := spawn(t, "-operator-link=file", "-data", dir, "-replay", fixture(t), "-listen", testListenAddr)
			if exited(t, p) == 0 || strings.Contains(p.stderr.String(), "#k=") {
				t.Fatal("an unusable private link destination must fail without publishing a token")
			}
			if kind == "shared" {
				files, err := os.ReadDir(dir)
				if err != nil || len(files) != 0 {
					t.Fatal("startup touched application files before refusing a shared directory")
				}
			}
			if kind != "shared" {
				got, err := os.ReadFile(path)
				if err != nil || string(got) != "existing content" {
					t.Fatal("existing file was changed")
				}
			}
		})
	}
}
