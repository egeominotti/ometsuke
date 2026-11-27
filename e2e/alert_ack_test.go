package e2e

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/mail"
	"net/textproto"
	"strings"
	"testing"
	"time"
)

// readSMTPMessage returns only after receiving the DATA terminator.
func readSMTPMessage(conn net.Conn) (*mail.Message, *textproto.Reader, error) {
	conn.SetDeadline(time.Now().Add(15 * time.Second))
	reader := textproto.NewReader(bufio.NewReader(conn))
	send := func(line string) error {
		_, err := fmt.Fprintf(conn, "%s\r\n", line)
		return err
	}
	if err := send("220 test ESMTP"); err != nil {
		return nil, nil, err
	}
	for _, command := range []string{"EHLO ", "MAIL FROM:", "RCPT TO:", "DATA"} {
		line, err := reader.ReadLine()
		if err != nil || !strings.HasPrefix(line, command) {
			return nil, nil, fmt.Errorf("expected SMTP %s, got %q, error %v", command, line, err)
		}
		if command == "DATA" {
			if err := send("354 ready"); err != nil {
				return nil, nil, err
			}
			body, err := reader.ReadDotBytes()
			if err != nil {
				return nil, nil, err
			}
			message, err := mail.ReadMessage(strings.NewReader(string(body)))
			return message, reader, err
		}
		if err := send("250 accepted"); err != nil {
			return nil, nil, err
		}
	}
	return nil, nil, fmt.Errorf("SMTP DATA missing")
}

// The relay accepts DATA, then holds the QUIT response until the worker stops.
func holdAfterSMTPAcceptance(conn net.Conn, accepted chan<- struct{}) error {
	defer conn.Close()
	_, reader, err := readSMTPMessage(conn)
	if err != nil {
		return err
	}
	if _, err := io.WriteString(conn, "250 accepted\r\n"); err != nil {
		return err
	}
	line, err := reader.ReadLine()
	if err != nil || line != "QUIT" {
		return fmt.Errorf("expected QUIT after acceptance, got %q, error %v", line, err)
	}
	close(accepted)
	_, err = io.Copy(io.Discard, conn)
	return err
}

func TestShutdownKeepsAcknowledgedEmailAcrossRestart(t *testing.T) {
	interruptAfterEmailAcceptance(t, false)
}

func TestSIGKILLAfterPositiveSMTPReplyPreventsAutomaticResend(t *testing.T) {
	interruptAfterEmailAcceptance(t, true)
}

func interruptAfterEmailAcceptance(t *testing.T, hard bool) {
	t.Helper()
	localDecisionEnv(t)
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	accepted, done := make(chan struct{}), make(chan error, 1)
	go func() {
		conn, err := ln.Accept()
		if err == nil {
			err = holdAfterSMTPAcceptance(conn, accepted)
		}
		done <- err
	}()
	data := t.TempDir()
	p := replayAlert(t, data, nil, "2026-01-02T12:00:00Z", "/usr/bin/true")
	cfg := map[string]any{"enabled": true, "smtp_host": "127.0.0.1", "smtp_port": ln.Addr().(*net.TCPAddr).Port, "smtp_mode": "loopback", "from": "from@example.test", "to": "to@example.test"}
	if code, _ := putJSON(t, p, alertsPath+"/channels/email", cfg, true); code != http.StatusOK {
		t.Fatalf("enable email: HTTP %d", code)
	}
	if err := p.stop(5 * time.Second); err != nil {
		t.Fatal(err)
	}
	p = replayAlert(t, data, nil, "2026-01-02T12:00:01Z", "/tmp/synthetic-alert")
	select {
	case <-accepted:
	case err := <-done:
		t.Fatalf("relay returned before acknowledging email: %v", err)
	case <-time.After(10 * time.Second):
		t.Fatal("relay did not acknowledge email")
	}
	if hard {
		if err := p.cmd.Process.Kill(); err != nil {
			t.Fatal(err)
		}
		<-p.exited
	} else if err := p.stop(5 * time.Second); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	p = replayAlert(t, data, nil, "2026-01-02T12:00:02Z", "/usr/bin/true")
	var view struct {
		Alerts []struct {
			Deliveries []struct {
				Channel, State string
				Attempts       int
			}
		}
	}
	p.getJSON(alertsPath, &view)
	if len(view.Alerts) != 1 {
		t.Fatalf("got %d alerts, want the acknowledged email", len(view.Alerts))
	}
	for _, r := range view.Alerts[0].Deliveries {
		if r.Channel == "email" {
			if r.Attempts != 1 || (r.State != "delivered" && !(hard && r.State == "uncertain")) {
				t.Fatalf("after restart, acknowledged email was %s with %d attempts", r.State, r.Attempts)
			}
			return
		}
	}
	t.Fatal("missing email receipt")
}
