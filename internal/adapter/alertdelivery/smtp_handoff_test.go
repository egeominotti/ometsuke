package alertdelivery

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/textproto"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
)

// receiveSMTPBody stops after the 354 reply. The test controls how the relay
// reads the content, observes the terminator and answers the transaction.
func receiveSMTPBody(conn net.Conn) (*textproto.Reader, error) {
	reader := textproto.NewReader(bufio.NewReader(conn))
	if _, err := io.WriteString(conn, "220 test\r\n"); err != nil {
		return nil, err
	}
	for _, prefix := range []string{"EHLO ", "MAIL FROM:", "RCPT TO:", "DATA"} {
		s, err := reader.ReadLine()
		if err != nil || !strings.HasPrefix(s, prefix) {
			return nil, fmt.Errorf("expected %s, got %q: %v", prefix, s, err)
		}
		reply := "250 ready\r\n"
		if prefix == "DATA" {
			reply = "354 ready\r\n"
		}
		if _, err := io.WriteString(conn, reply); err != nil {
			return nil, err
		}
	}
	return reader, nil
}

func TestSMTPFailedHandoffClosesSocketBeforeTerminator(t *testing.T) {
	bodyReceived := make(chan struct{})
	d := smtpListener(t, func(conn net.Conn) error {
		reader, err := receiveSMTPBody(conn)
		if err != nil {
			return err
		}
		for {
			line, err := reader.ReadLine()
			if err != nil {
				return err
			}
			if strings.HasPrefix(line, "Observed at:") {
				close(bodyReceived)
				break
			}
		}
		line, err := reader.ReadLine()
		if err != io.EOF {
			return fmt.Errorf("relay received %q after failed handoff, error %v", line, err)
		}
		return nil
	})
	failed := errors.New("storage unavailable")
	mark := func(ctx context.Context) error {
		select {
		case <-bodyReceived:
			return failed
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if err := New().Send(t.Context(), d, notification, mark); !errors.Is(err, failed) {
		t.Fatalf("send returned %v, want storage failure after writing the body", err)
	}
}

func TestSMTPClassifiesFinalReplies(t *testing.T) {
	for _, tc := range []struct {
		name, reply        string
		rejected, accepted bool
	}{
		{"temporary", "451 private reason", true, false},
		{"permanent", "550 private reason", true, false},
		{"disconnect", "", false, false},
		{"malformed", "unexpected private response", false, false},
		{"intermediate", "354 private response", false, false},
		{"positive", "251 forwarded", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := smtpListener(t, func(conn net.Conn) error {
				reader, err := receiveSMTPBody(conn)
				if err != nil {
					return err
				}
				if _, err := reader.ReadDotBytes(); err != nil {
					return err
				}
				if tc.reply != "" {
					_, err = fmt.Fprintf(conn, "%s\r\n", tc.reply)
				}
				return err
			})
			marked := false
			err := New().Send(t.Context(), d, notification, func(context.Context) error { marked = true; return nil })
			if !marked || (err == nil) != tc.accepted || errors.Is(err, port.ErrEmailRejected) != tc.rejected {
				t.Fatalf("marked=%v, error=%v", marked, err)
			}
			if err != nil && strings.Contains(err.Error(), "private") {
				t.Fatal("returned relay text")
			}
		})
	}
}
