package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeKey is a made-up credential; it must never reach the output.
const fakeKey = "fake-e2e-key-0123456789"

// exited waits for p to end on its own and returns its exit status.
func exited(t *testing.T, p *proc) int {
	t.Helper()
	select {
	case <-p.exited:
	case <-time.After(5 * time.Second):
		t.Fatal("ometsuke kept running on a configuration it should refuse")
	}
	return exitCode(p.err)
}

func TestBinaryRefusesBothSources(t *testing.T) {
	p := spawn(t, "-tetragon", "unix:///x", "-replay", "y", "-data", filepath.Join(t.TempDir(), "data"))
	if code := exited(t, p); code != 2 {
		t.Errorf("exit status = %d, want 2", code)
	}
	if got := p.stderr.String(); got != "ometsuke: give -tetragon or -replay, not both\n" {
		t.Errorf("stderr = %q, want the sentence", got)
	}
}

func TestBinaryRefusesAConfigFileOthersCanRead(t *testing.T) {
	conf := filepath.Join(t.TempDir(), "ometsuke.env")
	if err := os.WriteFile(conf, []byte("ANTHROPIC_API_KEY="+fakeKey+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(conf, 0o640); err != nil {
		t.Fatal(err)
	}
	p := spawn(t, "-config", conf, "-replay", fixture(t), "-data", filepath.Join(t.TempDir(), "data"), "-listen", freeAddr(t))
	if code := exited(t, p); code != 2 {
		t.Errorf("exit status = %d, want 2", code)
	}
	stderr := p.stderr.String()
	if !strings.Contains(stderr, conf+" is readable by others: run chmod 600 "+conf) {
		t.Errorf("stderr %q does not give the chmod", stderr)
	}
	if strings.Contains(stderr, fakeKey) {
		t.Errorf("stderr shows the key: %q", stderr)
	}
}

func TestBinaryRefusesAConfigFileThatIsALink(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "real.env")
	if err := os.WriteFile(real, []byte("ANTHROPIC_API_KEY="+fakeKey+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "ometsuke.env")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	p := spawn(t, "-config", link, "-replay", fixture(t), "-data", filepath.Join(dir, "data"), "-listen", freeAddr(t))
	if code := exited(t, p); code != 2 {
		t.Errorf("exit status = %d, want 2", code)
	}
	if stderr := p.stderr.String(); !strings.Contains(stderr, link+" is a symbolic link") || strings.Contains(stderr, fakeKey) {
		t.Errorf("stderr = %q, want the link refused and no key", stderr)
	}
}

func TestBinaryShowsNoValueOfAPositionalSetting(t *testing.T) {
	p := spawn(t, "ANTHROPIC_API_KEY="+fakeKey)
	if code := exited(t, p); code != 2 {
		t.Errorf("exit status = %d, want 2", code)
	}
	if stderr := p.stderr.String(); !strings.Contains(stderr, "ANTHROPIC_API_KEY=…") || strings.Contains(stderr, fakeKey) {
		t.Errorf("stderr = %q, want the name and not the value", stderr)
	}
}

func TestBinaryServesFromAConfigFile(t *testing.T) {
	modelStub(t, localDraft)
	t.Setenv("ANTHROPIC_API_KEY", "")
	dir := t.TempDir()
	conf := filepath.Join(dir, "ometsuke.env")
	body := "# test configuration\nOMETSUKE_REPLAY=\"" + fixture(t) + "\"\nOMETSUKE_DATA=" + filepath.Join(dir, "data") +
		"\nANTHROPIC_API_KEY=" + fakeKey + "\nANTHROPIC_BASE_URL=http://127.0.0.1:1\n"
	if err := os.WriteFile(conf, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	addr := freeAddr(t)
	p := spawn(t, "-config", conf, "-listen", addr)
	p.base = "http://" + addr
	p.waitReady()
	p.entries(11, 5*time.Second)
	if err := p.stop(5 * time.Second); err != nil {
		t.Fatalf("exit status: %v, want 0", err)
	}
	if strings.Contains(p.stderr.String(), fakeKey) {
		t.Errorf("the log shows the key: %s", p.stderr.String())
	}
}
