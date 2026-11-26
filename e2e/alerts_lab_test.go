//go:build linux

package e2e

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// The receiver must see the correlation before this test opens the Alert API.
// A healthy client and a transient delivery failure exercise both sides of the boundary.
func TestLabAlertDeliversWithoutAnOpenConsole(t *testing.T) {
	socket := autonomyLabSocket(t)
	localDecisionEnv(t)
	scope, err := os.MkdirTemp("/var/tmp", "ometsuke-alert-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(scope); err != nil {
			t.Error(err)
		}
	})
	target := filepath.Join(scope, "collector")
	labCommand(t, "cp", "/usr/bin/python3", target)
	var attempts atomic.Int32
	deliveries := make(chan string, 4)
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/health" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodPost || r.URL.Path != "/notify" {
			http.NotFound(w, r)
			return
		}
		var payload map[string]string
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&payload); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		for field := range payload {
			if !slices.Contains([]string{"id", "kind", "severity", "observed_at"}, field) {
				t.Errorf("unexpected notification field %q", field)
			}
		}
		if payload["kind"] == "temporary-exec-tcp" {
			if payload["id"] == "" || r.Header.Get("Idempotency-Key") != payload["id"] {
				t.Error("expected the delivery ID to identify repeat attempts")
			}
			select {
			case deliveries <- payload["id"]:
			default:
				t.Error("unexpected duplicate delivery")
			}
			if attempts.Add(1) == 1 {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(receiver.Close)
	normal := "/usr/bin/python3"
	// Keep the out-of-scope control visible to the ledger.
	filter := fmt.Sprintf("(process_exec != null && process_exec.process.binary in [%q,%q]) || (process_kprobe != null && process_kprobe.process.binary == %q)", target, normal, target)
	p := startSettings(t, nil, "-tetragon", socket, "-tetragon-filter", filter, "-docker", "off")
	p.waitAgent("connected")
	name := "lab-alert-" + strings.ToLower(rand.Text()[:12])
	ownLabPolicy(t, name)
	watch := strings.NewReplacer("ometsuke-lab-watch", name, "operator: Prefix, values: [/tmp/ometsuke-lab/]", fmt.Sprintf("operator: In, values: [%q]", target)).Replace(policyFixture(t, "ometsuke-lab-watch"))
	p.policyPost("/load", map[string]string{"text": watch, "reason": "Observe the disposable alert verification client."}, http.StatusOK)
	settings := map[string]any{"enabled": true, "webhook_url": receiver.URL + "/notify"}
	if code, _ := putJSON(t, p, "/api/v1/alerts/settings", settings, true); code != http.StatusOK {
		t.Fatalf("configure receiver HTTP %d", code)
	}
	connect := func(path string) {
		t.Helper()
		labCommand(t, path, "-c", "import sys,urllib.request;assert urllib.request.build_opener(urllib.request.ProxyHandler({})).open(sys.argv[1],timeout=5).status==204", receiver.URL+"/health")
	}
	connect(normal)
	connect(target)
	receive := func() string {
		t.Helper()
		select {
		case id := <-deliveries:
			return id
		case <-time.After(15 * time.Second):
			t.Fatal("the receiver did not get the correlation while the console was closed")
			return ""
		}
	}
	first := receive()
	if receive() != first {
		t.Fatal("retry changed the notification ID")
	}
	labWait(t, "delivery receipt linked to the two actual kernel events", 5*time.Second, func() bool {
		var page struct {
			Alerts []struct {
				ID       string
				State    string   `json:"delivery_state"`
				Evidence []string `json:"evidence_ids"`
				Attempts int
			}
		}
		p.getJSON("/api/v1/alerts", &page)
		for _, a := range page.Alerts {
			if a.ID != first || a.State != "delivered" {
				continue
			}
			if a.Attempts != 2 || len(a.Evidence) != 2 {
				t.Fatalf("receipt reported %d attempts, %d evidence links", a.Attempts, len(a.Evidence))
			}
			var kinds []string
			var execution string
			for _, id := range a.Evidence {
				var detail labDetail
				p.getJSON("/api/v1/entries/"+id, &detail)
				e := detail.Entry
				if e.ID != id || e.Process.Binary != target || e.Process.ExecID == "" || execution != "" && execution != e.Process.ExecID {
					t.Fatal("evidence did not resolve to the private client's execution")
				}
				execution = e.Process.ExecID
				kinds = append(kinds, e.Kind)
			}
			return slices.Contains(kinds, "exec") && slices.Contains(kinds, "kprobe")
		}
		return false
	})
	t.Log("Received the live correlation without opening Alert; the same ID survived HTTP 503 and HTTP 204 and resolved to both kernel events.")
}
