package e2e

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestSMTPHandoffSurvivesSIGKILL(t *testing.T) {
	for _, resolution := range []string{"delivered", "failed", "retry"} {
		t.Run(resolution, func(t *testing.T) {
			localDecisionEnv(t)
			relay, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
			if err != nil {
				t.Fatal(err)
			}
			defer relay.Close()
			receive := func() (net.Conn, string) {
				t.Helper()
				relay.SetDeadline(time.Now().Add(10 * time.Second))
				conn, err := relay.Accept()
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { conn.Close() })
				m, _, err := readSMTPMessage(conn)
				if err != nil {
					t.Fatal(err)
				}
				return conn, m.Header.Get("Message-ID")
			}
			data := t.TempDir()
			p := replayAlert(t, data, nil, "2026-01-02T12:00:00Z", "/usr/bin/true")
			configure := func(fields map[string]any) string {
				t.Helper()
				code, body := putJSON(t, p, alertsPath+"/channels/email", fields, true)
				var conf wireChannel
				if code != http.StatusOK || json.Unmarshal([]byte(body), &conf) != nil || conf.Revision == "" {
					t.Fatalf("configure email: HTTP %d", code)
				}
				return conf.Revision
			}
			revision := configure(map[string]any{"enabled": true, "smtp_host": "127.0.0.1", "smtp_port": relay.Addr().(*net.TCPAddr).Port,
				"smtp_mode": "loopback", "from": "from@example.test", "to": "to@example.test"})
			if err := p.stop(5 * time.Second); err != nil {
				t.Fatal(err)
			}
			p = replayAlert(t, data, nil, "2026-01-02T12:00:01Z", "/tmp/synthetic-alert")
			first, messageID := receive()
			id, ok := strings.CutSuffix(strings.TrimPrefix(messageID, "<"), "@ometsuke.localhost>")
			if !ok || id == "" {
				t.Fatalf("invalid Message-ID %q", messageID)
			}
			// The relay has the complete message. Kill the client before its final
			// response: only the relay can tell whether it queued or discarded it.
			if err := p.cmd.Process.Kill(); err != nil {
				t.Fatal(err)
			}
			<-p.exited
			first.Close()
			p = replayAlert(t, data, nil, "2026-01-02T12:00:02Z", "/tmp/fresh-alert")
			checkEmailReceipt(t, p, id, "uncertain", 1)
			checkUncertainEmailQueue(t, p, id, messageID, revision, true)
			if resp, _ := p.fetch(http.MethodGet, alertsPath+"/email/uncertain?after=bad", ""); resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("invalid queue cursor: HTTP %d", resp.StatusCode)
			}
			fresh, freshID := receive()
			if freshID == messageID {
				t.Fatal("restart transmitted an uncertain email")
			}
			io.WriteString(fresh, "250 queued\r\n")
			fresh.Close()
			resolve := func(choice, expected string, want int) {
				t.Helper()
				body := map[string]any{"expected_attempts": 1, "expected_revision": expected, "resolution": choice}
				if code := p.casePost(alertsPath+"/"+id+"/email/resolve", body, nil); code != want {
					t.Fatalf("resolve %s: HTTP %d, want %d", choice, code, want)
				}
			}
			if resolution != "retry" {
				updated := configure(map[string]any{"enabled": true, "to": "replacement@example.test", "expected_revision": revision})
				resolve(resolution, revision, http.StatusConflict)
				resolve("retry", updated, http.StatusConflict)
				resolve(resolution, updated, http.StatusNoContent)
				checkEmailReceipt(t, p, id, resolution, 1)
				resolve(resolution, updated, http.StatusConflict)
			} else {
				resolve("retry", revision, http.StatusNoContent)
				retry, retryID := receive()
				if retryID != messageID {
					t.Fatalf("operator retry had Message-ID %q, want %q", retryID, messageID)
				}
				io.WriteString(retry, "250 queued\r\n")
				retry.Close()
				checkEmailReceipt(t, p, id, "delivered", 2)
				resolve("retry", revision, http.StatusConflict)
			}
			checkUncertainEmailQueue(t, p, id, messageID, revision, false)
			if resolution == "failed" {
				if err := p.stop(5 * time.Second); err != nil {
					t.Fatal(err)
				}
				p = replayAlert(t, data, nil, "2026-01-02T12:00:03Z", "/tmp/after-resolution")
				next, nextID := receive()
				if nextID == messageID {
					t.Fatal("restarted worker sent the failed message to the replacement recipient")
				}
				io.WriteString(next, "250 queued\r\n")
				next.Close()
				checkEmailReceipt(t, p, id, "failed", 1)
				body := settingsBody(t, p, "/api/v1/audit/export", []string{"from@example.test", "to@example.test", "replacement@example.test"})
				var count int
				for line := range strings.Lines(body) {
					var record wireAuditRecord
					if err := json.Unmarshal([]byte(line), &record); err != nil {
						t.Fatal(err)
					}
					if record.Action == "alert-email-resolve" && record.Subject == id {
						count++
						if record.Detail != "failed" || record.ActorKind != "operator" || record.Reason != "Relay confirmed non-acceptance for email attempt 1." {
							t.Fatalf("incorrect resolution audit: %+v", record)
						}
					}
				}
				if count != 1 {
					t.Fatalf("expected one operator resolution, got %d", count)
				}
			}
		})
	}
}

func checkUncertainEmailQueue(t *testing.T, p *proc, id, messageID, revision string, held bool) {
	t.Helper()
	var overview struct {
		HasUncertainEmail bool `json:"has_uncertain_email"`
	}
	p.getJSON(alertsPath, &overview)
	var page struct {
		Emails []struct {
			ID         string
			ObservedAt time.Time `json:"observed_at"`
			Receipt    struct {
				Channel, State  string
				Attempts        int
				MessageID       string `json:"message_id"`
				AttemptRevision string `json:"attempt_revision"`
			}
		}
		Next *string
	}
	p.getJSON(alertsPath+"/email/uncertain", &page)
	if overview.HasUncertainEmail != held || (len(page.Emails) > 0) != held || page.Next != nil {
		t.Fatalf("uncertain email queue: flag=%v rows=%d next=%v, expected held=%v", overview.HasUncertainEmail, len(page.Emails), page.Next, held)
	}
	if held {
		m := page.Emails[0]
		if len(page.Emails) != 1 || m.ID != id || m.ObservedAt.IsZero() || m.Receipt.Channel != "email" || m.Receipt.State != "uncertain" ||
			m.Receipt.Attempts != 1 || m.Receipt.AttemptRevision != revision || m.Receipt.MessageID != messageID {
			t.Fatalf("reconciliation queue disagrees with SMTP: %+v", m)
		}
	}
}

func checkEmailReceipt(t *testing.T, p *proc, id, state string, attempts int) {
	t.Helper()
	var last string
	var count int
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); {
		var view struct {
			Alerts []struct {
				ID         string
				Deliveries []struct {
					Channel, State string
					Attempts       int
				}
			}
		}
		p.getJSON(alertsPath, &view)
		for _, record := range view.Alerts {
			for _, d := range record.Deliveries {
				if record.ID == id && d.Channel == "email" {
					last, count = d.State, d.Attempts
					if last == state && count == attempts {
						return
					}
				}
			}
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("email receipt %s has state %q, attempts %d; want %q, %d", id, last, count, state, attempts)
}
