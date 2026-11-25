//go:build linux

package tetragon_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	api "github.com/cilium/tetragon/api/v1/tetragon"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/encoding/protojson"
	_ "google.golang.org/protobuf/types/known/structpb"   // the Any values of GetInfo.conf
	_ "google.golang.org/protobuf/types/known/wrapperspb" // the Any values of GetInfo.conf

	"github.com/egeominotti/ometsuke/internal/adapter/tetragon"
	"github.com/egeominotti/ometsuke/internal/adapter/tetragon/tetragontest"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// labAddr returns the real agent's address, or skips the test when
// OMETSUKE_LAB_TETRAGON is not set.
func labAddr(t *testing.T) string {
	t.Helper()
	addr := os.Getenv("OMETSUKE_LAB_TETRAGON")
	if addr == "" {
		t.Skip("set OMETSUKE_LAB_TETRAGON to the lab agent's socket, such as unix:///var/run/tetragon/tetragon.sock")
	}
	return addr
}

// labAgent dials the real agent and closes it when the test ends.
func labAgent(t *testing.T, d tetragon.Dialer) port.Agent {
	t.Helper()
	a, err := d.Dial(t.Context(), labAddr(t))
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	t.Cleanup(func() { _ = a.Close() })
	return a
}

// marker is an argument no other process on the VM carries.
func marker() string { return "ometsuke-lab-" + strings.ToLower(rand.Text()[:12]) }

// awaitMarkerExec runs /usr/bin/true with mark every 500 ms, since the agent
// sends only what happens after the stream opened, until a's stream yields
// its exec, and returns every entry yielded before it. It fails the test
// after 5 s.
func awaitMarkerExec(t *testing.T, a port.Agent, mark string) []ledger.Entry {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	go func() {
		for ctx.Err() == nil {
			_ = exec.CommandContext(ctx, "/usr/bin/true", mark).Run()
			select {
			case <-ctx.Done():
			case <-time.After(500 * time.Millisecond):
			}
		}
	}()
	var seen []ledger.Entry
	for e, err := range a.Events(ctx) {
		if err != nil {
			t.Fatalf("Events: %v", err)
		}
		seen = append(seen, e)
		if e.Kind == ledger.KindExec && e.Process.Binary == "/usr/bin/true" && strings.Contains(e.Process.Args, mark) {
			return seen
		}
	}
	t.Fatalf("no exec of /usr/bin/true %s within 5 s (%d other entries)", mark, len(seen))
	return nil
}

func TestLabEvents(t *testing.T) {
	a := labAgent(t, tetragon.Dialer{})
	awaitMarkerExec(t, a, marker())
	if st := a.Stream(); st.Received == 0 {
		t.Errorf("Stream = %+v, want the received events counted", st)
	}
}

func TestLabFilter(t *testing.T) {
	mark := marker()
	a := labAgent(t, tetragon.Dialer{Filter: fmt.Sprintf("process_exec.process.arguments.contains(%q)", mark)})
	for _, e := range awaitMarkerExec(t, a, mark) {
		if !strings.Contains(e.Process.Args, mark) {
			t.Errorf("the filter let through %s %s", e.Kind, e.Process.Binary)
		}
	}
}

func TestLabABadFilterIsRefused(t *testing.T) {
	a := labAgent(t, tetragon.Dialer{Filter: "process_exec.process.no_such_field == 1"})
	var failures []error
	for _, err := range a.Events(t.Context()) {
		if err != nil {
			failures = append(failures, err)
		}
	}
	if len(failures) != 1 || !errors.Is(failures[0], tetragon.ErrRefused) || !errors.Is(failures[0], errs.ErrInvalid) ||
		!strings.Contains(failures[0].Error(), "Tetragon refused the event stream: error compiling CEL expression") {
		t.Errorf("Events yielded %v, want one ErrRefused naming the CEL error", failures)
	}
}

func TestLabInfo(t *testing.T) {
	info, err := labAgent(t, tetragon.Dialer{}).Info(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(info.Version, "1.8.0") || !info.Running {
		t.Errorf("Info = version %q running %v detail %q, want 1.8.0 and running", info.Version, info.Running, info.Detail)
	}
	capture, err := tetragontest.Capture()
	if err != nil {
		t.Fatal(err)
	}
	var want, got []string
	for _, p := range capture.GetProbes() {
		want = append(want, p.GetName())
	}
	for _, p := range info.Probes {
		got = append(got, p.Name)
	}
	if !slices.Equal(got, want) {
		t.Errorf("probes = %q, want the capture's %q", got, want)
	}
	if len(info.Conf) != len(capture.GetConf()) {
		t.Errorf("Conf has %d values, want the capture's %d", len(info.Conf), len(capture.GetConf()))
	}
}

// TestLabCaptureInfo writes GetInfo's answer, as protojson, to the file
// OMETSUKE_LAB_CAPTURE_INFO names. It is how testdata/tetragon/info.json was
// taken: `tetra info` prints the probes as a map, which loses their order.
func TestLabCaptureInfo(t *testing.T) {
	addr := labAddr(t)
	out := os.Getenv("OMETSUKE_LAB_CAPTURE_INFO")
	if out == "" {
		t.Skip("set OMETSUKE_LAB_CAPTURE_INFO to the file to write")
	}
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := api.NewFineGuidanceSensorsClient(conn).GetInfo(ctx, &api.GetInfoRequest{})
	if err != nil {
		t.Fatal(err)
	}
	b, err := protojson.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	if b, err = layout(b); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

// layout prints GetInfo's protojson with one probe and one setting per line,
// so the capture stays short enough to read; protojson itself varies its
// spacing on purpose.
func layout(b []byte) ([]byte, error) {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(b, &top); err != nil {
		return nil, err
	}
	var keys []string
	for _, k := range []string{"version", "name", "probes", "conf", "build"} {
		if _, ok := top[k]; ok {
			keys = append(keys, k)
		}
	}
	if len(keys) != len(top) {
		return nil, fmt.Errorf("GetInfo has fields the layout does not know: %d of %d known", len(keys), len(top))
	}
	var out bytes.Buffer
	out.WriteString("{\n")
	for i, k := range keys {
		fmt.Fprintf(&out, "  %q: ", k)
		var items []json.RawMessage
		if json.Unmarshal(top[k], &items) == nil {
			out.WriteString("[\n")
			for j, it := range items {
				out.WriteString("    ")
				if err := json.Compact(&out, it); err != nil {
					return nil, err
				}
				out.WriteString(lineEnd(j, len(items)))
			}
			out.WriteString("  ]")
		} else if err := json.Compact(&out, top[k]); err != nil {
			return nil, err
		}
		out.WriteString(lineEnd(i, len(keys)))
	}
	out.WriteString("}\n")
	return out.Bytes(), nil
}

// lineEnd ends line i of n: with a comma, except the last.
func lineEnd(i, n int) string {
	if i < n-1 {
		return ",\n"
	}
	return "\n"
}
