package e2e

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

const alertsPath = "/api/v1/alerts"

type wireAlert struct {
	ID            string
	Title         string
	ObservedAt    time.Time `json:"observed_at"`
	Kind          string
	Severity      string
	DeliveryState string `json:"delivery_state"`
	Attempts      int
	EvidenceIDs   []string `json:"evidence_ids"`
}

func TestAlertWebhookRetriesWithoutAViewerAndHonorsDisable(t *testing.T) {
	localDecisionEnv(t)
	const secret = "synthetic-webhook-secret"
	var calls atomic.Int32
	received := make(chan map[string]any, 4)
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/"+secret {
			t.Error("webhook used the wrong method or path")
		}
		raw, err := io.ReadAll(r.Body)
		var body map[string]any
		if err != nil || json.Unmarshal(raw, &body) != nil || len(body) != 4 || body["id"] == "" || body["id"] != r.Header.Get("Idempotency-Key") || body["kind"] != "temporary-exec" || body["severity"] != "medium" || body["observed_at"] == nil {
			t.Error("webhook did not carry the expected minimal envelope")
		}
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
		} else {
			w.WriteHeader(http.StatusNoContent)
		}
		select {
		case received <- body:
		default:
			t.Error("unexpected extra webhook")
		}
	}))
	t.Cleanup(hook.Close)
	data := t.TempDir()
	p := replayAlert(t, data, []string{secret}, "2026-01-02T12:00:00Z", "/usr/bin/true")
	edit := map[string]any{"enabled": true, "webhook_url": hook.URL + "/" + secret}
	path := alertsPath + "/settings"
	if code, _ := putJSON(t, p, path, edit, false); code != 403 {
		t.Fatalf("missing token: HTTP %d", code)
	}
	var initial struct {
		Settings struct {
			Enabled bool
			Host    string `json:"destination_host"`
		}
		Alerts json.RawMessage
	}
	p.getJSON(alertsPath, &initial)
	if initial.Settings.Enabled || initial.Settings.Host != "" || string(initial.Alerts) != "[]" {
		t.Fatal("fresh installation should have an empty history and no webhook")
	}
	rejected := map[string]any{"enabled": true, "webhook_url": "https://user:" + secret + "@example.test"}
	status, refusal := putJSON(t, p, path, rejected, true)
	assertNoCredentialValues(t, refusal, []string{secret})
	if status != http.StatusBadRequest {
		t.Fatalf("credential-bearing authority: HTTP %d", status)
	}
	code, body := putJSON(t, p, path, edit, true)
	assertNoCredentialValues(t, body, []string{secret})
	var settings struct {
		Enabled bool
		Host    string `json:"destination_host"`
	}
	if code != 200 || json.Unmarshal([]byte(body), &settings) != nil || !settings.Enabled || settings.Host != "127.0.0.1" {
		t.Fatalf("configure webhook HTTP %d, host %q", code, settings.Host)
	}
	if err := p.stop(5 * time.Second); err != nil {
		t.Fatal(err)
	}

	p = replayAlert(t, data, []string{secret}, "2026-01-02T12:00:01Z", "/tmp/synthetic-alert")
	var firstID string
	for n := range 2 {
		select {
		case payload := <-received:
			id, _ := payload["id"].(string)
			if n == 0 {
				firstID = id
			} else if id != firstID {
				t.Fatal("retry changed idempotency key")
			}
		case <-time.After(12 * time.Second):
			t.Fatal("webhook was not delivered before the alerts page was opened")
		}
	}
	sent := waitWireAlert(t, p, "delivered")
	if sent.ID != firstID || sent.Title == "" || sent.ObservedAt.IsZero() || sent.Kind != "temporary-exec" || sent.Severity != "medium" || sent.Attempts != 2 || len(sent.EvidenceIDs) != 1 {
		t.Fatalf("unmatched delivered alert: %+v", sent)
	}
	var evidence wireDetail
	p.getJSON("/api/v1/entries/"+sent.EvidenceIDs[0], &evidence)
	if evidence.Entry.Process.Binary != "/tmp/synthetic-alert" {
		t.Fatal("wrong ledger evidence")
	}
	code, body = putJSON(t, p, path, map[string]any{"enabled": false}, true)
	assertNoCredentialValues(t, body, []string{secret})
	if code != 200 {
		t.Fatalf("disable HTTP %d", code)
	}
	if err := p.stop(5 * time.Second); err != nil {
		t.Fatal(err)
	}
	p = replayAlert(t, data, []string{secret}, "2026-01-02T13:00:01Z", "/tmp/synthetic-alert")
	disabled := waitWireAlert(t, p, "disabled")
	if disabled.Attempts != 0 || disabled.ID == firstID || calls.Load() != 2 {
		t.Fatal("disabled channel sent or lost the new observation")
	}
	settingsBody(t, p, alertsPath, []string{secret})
}

func waitWireAlert(t *testing.T, p *proc, state string) wireAlert {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		var result struct{ Alerts []wireAlert }
		p.getJSON(alertsPath, &result)
		for _, a := range result.Alerts {
			if a.DeliveryState == state {
				return a
			}
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("no alert reached %q", state)
	return wireAlert{}
}

func replayAlert(t *testing.T, data string, secrets []string, stamp, binary string) *proc {
	t.Helper()
	line := `{"node_name":"synthetic","time":"` + stamp + `","process_exec":{"process":{"exec_id":"YWxlcnQ=","pid":100,"binary":"` + binary + `"}}}`
	file := filepath.Join(t.TempDir(), "alert.jsonl")
	if err := os.WriteFile(file, []byte(line+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return startSettingsIn(t, data, secrets, "-replay", file)
}
