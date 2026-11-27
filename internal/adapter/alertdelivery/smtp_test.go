package alertdelivery

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http/httptest"
	"net/mail"
	"net/textproto"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/alert"
)

func acceptHandoff(context.Context) error { return nil }

func smtpListener(t *testing.T, serve func(net.Conn) error) alert.Destination {
	t.Helper()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		conn, err := ln.Accept()
		if err == nil {
			defer conn.Close()
			conn.SetDeadline(time.Now().Add(5 * time.Second))
			err = serve(conn)
		}
		done <- err
	}()
	t.Cleanup(func() {
		ln.Close()
		if err := <-done; err != nil {
			t.Errorf("SMTP stub: %v", err)
		}
	})
	host, port, _ := net.SplitHostPort(ln.Addr().String())
	number, _ := strconv.Atoi(port)
	return alert.Destination{Channel: alert.Email, SMTPHost: host, SMTPPort: number, SMTPMode: "loopback", From: "robot@example.test", To: "ops@example.test"}
}

func smtpTLSFixture(t *testing.T) (*tls.Config, *x509.CertPool) {
	t.Helper()
	srv := httptest.NewTLSServer(nil)
	defer srv.Close()
	cert := srv.TLS.Certificates[0]
	roots := x509.NewCertPool()
	roots.AddCert(srv.Certificate())
	return &tls.Config{Certificates: []tls.Certificate{cert}}, roots
}

func smtpConversation(conn net.Conn, mode string, cfg *tls.Config, message chan<- string) error {
	if mode == "tls" {
		conn = tls.Server(conn, cfg)
	}
	client := textproto.NewReader(bufio.NewReader(conn))
	send := func(response string) error { _, err := fmt.Fprintf(conn, "%s\r\n", response); return err }
	if err := send("220 test ESMTP"); err != nil {
		return err
	}
	cipher := mode == "tls"
	authenticated := false
	for {
		line, err := client.ReadLine()
		if err != nil {
			return err
		}
		switch {
		case strings.HasPrefix(line, "EHLO "):
			if mode == "starttls" && !cipher {
				err = send("250-test\r\n250 STARTTLS")
			} else if cipher {
				err = send("250-test\r\n250 AUTH PLAIN")
			} else {
				err = send("250 test")
			}
		case line == "STARTTLS" && mode == "starttls" && !cipher:
			if err := send("220 ready"); err != nil {
				return err
			}
			conn = tls.Server(conn, cfg)
			client = textproto.NewReader(bufio.NewReader(conn))
			cipher = true
		case strings.HasPrefix(line, "AUTH PLAIN ") && cipher:
			auth, decodeErr := base64.StdEncoding.DecodeString(strings.TrimPrefix(line, "AUTH PLAIN "))
			if decodeErr != nil || string(auth) != "\x00robot\x00test-secret" {
				return errors.New("incorrect SASL PLAIN credentials")
			}
			authenticated = true
			err = send("235 accepted")
		case line == "MAIL FROM:<robot@example.test>", line == "RCPT TO:<ops@example.test>":
			if mode != "loopback" && !authenticated {
				return errors.New("envelope before TLS authentication")
			}
			err = send("250 accepted")
		case line == "DATA":
			if err := send("354 ready"); err != nil {
				return err
			}
			data, err := client.ReadDotBytes()
			if err != nil {
				return err
			}
			message <- string(data)
			// DATA was accepted even if the server disconnects before QUIT.
			return send("250 queued")
		default:
			return errors.New("unexpected SMTP command")
		}
		if err != nil {
			return err
		}
	}
}

func TestSMTPDeliversOverLocalRelayAndAuthenticatedTLS(t *testing.T) {
	cfg, roots := smtpTLSFixture(t)
	for _, mode := range []string{"loopback", "tls", "starttls"} {
		t.Run(mode, func(t *testing.T) {
			message := make(chan string, 1)
			d := smtpListener(t, func(c net.Conn) error { return smtpConversation(c, mode, cfg, message) })
			d.SMTPMode = mode
			var err error
			if mode == "loopback" {
				err = New().Send(t.Context(), d, notification, acceptHandoff)
			} else {
				d.SMTPUser, d.SMTPPassword = "robot", "test-secret"
				err = sendSMTP(t.Context(), d, notification, roots, acceptHandoff)
			}
			if err != nil {
				t.Fatal(err)
			}
			m, err := mail.ReadMessage(strings.NewReader(<-message))
			if err != nil {
				t.Fatal(err)
			}
			body, err := io.ReadAll(m.Body)
			if err != nil || m.Header.Get("From") != d.From || m.Header.Get("To") != d.To || m.Header.Get("Message-ID") != "<opaque-123@ometsuke.localhost>" ||
				m.Header.Get("Subject") != "Ometsuke alert" || strings.TrimSpace(string(body)) != "Ometsuke alert\nID: opaque-123\nKind: temporary-exec-tcp\nSeverity: high\nObserved at: 1970-01-01T00:00:01Z" {
				t.Fatal("incorrect mail headers or body")
			}
		})
	}
}

func TestSMTPRefusesUntrustedCertificate(t *testing.T) {
	cfg, _ := smtpTLSFixture(t)
	d := smtpListener(t, func(conn net.Conn) error {
		if err := tls.Server(conn, cfg).Handshake(); err == nil {
			return errors.New("client trusted unknown certificate")
		}
		return nil
	})
	d.SMTPMode = "tls"
	if err := New().Send(t.Context(), d, notification, acceptHandoff); err == nil {
		t.Fatal("accepted untrusted certificate")
	}
}

func TestSMTPRejectsMissingSTARTTLSWithoutSendingCredentials(t *testing.T) {
	d := smtpListener(t, func(conn net.Conn) error {
		reader := textproto.NewReader(bufio.NewReader(conn))
		fmt.Fprint(conn, "220 test ESMTP\r\n")
		if _, err := reader.ReadLine(); err != nil {
			return err
		}
		fmt.Fprint(conn, "250 test\r\n")
		line, err := reader.ReadLine()
		if err == nil && line != "QUIT" {
			return errors.New("client continued without STARTTLS")
		}
		return nil
	})
	d.SMTPMode = "starttls"
	d.SMTPUser, d.SMTPPassword = "robot", "test-secret"
	err := New().Send(t.Context(), d, notification, acceptHandoff)
	if err == nil || strings.Contains(err.Error(), d.SMTPPassword) {
		t.Fatalf("missing or unsafe error: %v", err)
	}
}

func TestSMTPCancellationInterruptsStalledGreeting(t *testing.T) {
	accepted := make(chan struct{})
	d := smtpListener(t, func(c net.Conn) error { close(accepted); _, err := io.Copy(io.Discard, c); return err })
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- New().Send(ctx, d, notification, acceptHandoff) }()
	select {
	case <-accepted:
	case err := <-done:
		t.Fatalf("no connection: %v", err)
	case <-time.After(time.Second):
		t.Fatal("no connection")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("wrong error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("cancellation did not release socket")
	}
}
