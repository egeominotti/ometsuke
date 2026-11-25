package tetragon_test

import (
	"bufio"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	api "github.com/cilium/tetragon/api/v1/tetragon"
	"google.golang.org/protobuf/encoding/protojson"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/tetragonmap"
	"github.com/egeominotti/ometsuke/internal/adapter/tetragon"
	"github.com/egeominotti/ometsuke/internal/adapter/tetragon/tetragontest"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

const lab = "../../../testdata/recordings/lab-docker-exec.jsonl"

// labEntries maps the lab recording line by line, as the agent must.
func labEntries(t *testing.T) []ledger.Entry {
	t.Helper()
	f, err := os.Open(lab)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	var es []ledger.Entry
	for sc.Scan() {
		ev := &api.GetEventsResponse{}
		if err := protojson.Unmarshal(sc.Bytes(), ev); err != nil {
			t.Fatal(err)
		}
		e, err := tetragonmap.Entry(ev)
		if err != nil {
			t.Fatal(err)
		}
		es = append(es, e)
	}
	if len(es) != 53 {
		t.Fatalf("the lab recording maps to %d entries, want 53", len(es))
	}
	return es
}

// dial connects a Dialer to s and closes the agent when the test ends.
func dial(t *testing.T, s *tetragontest.Server, d tetragon.Dialer) port.Agent {
	t.Helper()
	a, err := d.Dial(t.Context(), s.Addr())
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	t.Cleanup(func() { _ = a.Close() })
	return a
}

func TestAgentMeetsTheContract(t *testing.T) {
	porttest.RunAgentContract(t, func(t *testing.T) port.Agent {
		return dial(t, tetragontest.Start(t, tetragontest.Options{Recording: lab, EndAfterRecording: true}), tetragon.Dialer{})
	}, labEntries(t))
	porttest.RunAgentBreakContract(t, func(t *testing.T) (port.Agent, func()) {
		s := tetragontest.Start(t, tetragontest.Options{Recording: lab})
		return dial(t, s, tetragon.Dialer{}), s.Break
	})
}

func TestStreamReceivedCountsTheRecording(t *testing.T) {
	a := dial(t, tetragontest.Start(t, tetragontest.Options{Recording: lab, EndAfterRecording: true}), tetragon.Dialer{})
	for _, err := range a.Events(t.Context()) {
		if err != nil {
			t.Fatal(err)
		}
	}
	if got := a.Stream(); got != (health.Stream{Received: 53}) {
		t.Errorf("Stream = %+v, want 53 received and nothing else", got)
	}
}

// detailOf dials addr and returns the detail of the refusal, which must be an
// ErrUnavailable titled "Tetragon did not answer".
func detailOf(t *testing.T, addr string) string {
	t.Helper()
	_, err := tetragon.Dialer{}.Dial(t.Context(), addr)
	title, detail, ok := errs.Words(err)
	if !errors.Is(err, errs.ErrUnavailable) || !ok || title != "Tetragon did not answer" {
		t.Fatalf("Dial(%q) = %v, want ErrUnavailable titled \"Tetragon did not answer\"", addr, err)
	}
	return detail
}

// shortDir is a temporary directory whose socket paths fit in sun_path,
// which t.TempDir does not promise on macOS.
func shortDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "tg")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

func TestAMissingSocketSaysSo(t *testing.T) {
	path := filepath.Join(shortDir(t), "tetragon.sock")
	if d := detailOf(t, "unix://"+path); !strings.Contains(d, "is Tetragon running?") || !strings.Contains(d, path) {
		t.Errorf("detail = %q, want it to name %s and ask whether Tetragon runs", d, path)
	}
}

func TestASocketThatMayNotBeOpenedSaysWhatToDo(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root may open any socket")
	}
	path := filepath.Join(shortDir(t), "tetragon.sock")
	l, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	if d := detailOf(t, "unix://"+path); !strings.Contains(d, "add it to the socket's group") {
		t.Errorf("detail = %q, want what to do", d)
	}
}

func TestASocketNobodyListensOnSaysSo(t *testing.T) {
	path := filepath.Join(shortDir(t), "tetragon.sock")
	l, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	l.(*net.UnixListener).SetUnlinkOnClose(false)
	_ = l.Close()
	if d := detailOf(t, "unix://"+path); !strings.Contains(d, "nothing is listening at "+path) {
		t.Errorf("detail = %q, want nothing listening", d)
	}
}

func TestAnAddressThatIsNotAnAbsoluteSocketIsInvalid(t *testing.T) {
	for _, addr := range []string{"tcp://127.0.0.1:1", "unix://relative", "localhost:54321"} {
		if _, err := (tetragon.Dialer{}).Dial(t.Context(), addr); !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("Dial(%q) = %v, want ErrInvalid", addr, err)
		}
	}
}
