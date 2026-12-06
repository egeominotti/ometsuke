package alertdelivery

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/smtp"
	"net/textproto"
	"strconv"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/serviceurl"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
)

func sendSMTP(parent context.Context, d alert.Destination, n alert.Notification, roots *x509.CertPool, beforeHandoff func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(parent, deliveryTimeout)
	defer cancel()
	addr := net.JoinHostPort(d.SMTPHost, strconv.Itoa(d.SMTPPort))
	dialer := serviceurl.SafeDialer(deliveryTimeout)
	raw, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("cannot connect to SMTP server")
	}
	defer raw.Close()
	stop := context.AfterFunc(ctx, func() { raw.Close() })
	defer stop()
	cfg := &tls.Config{ServerName: d.SMTPHost, RootCAs: roots, MinVersion: tls.VersionTLS12}
	var conn net.Conn = raw
	if d.SMTPMode == "tls" {
		conn = tls.Client(raw, cfg)
	}
	err = smtpExchange(ctx, conn, cfg, d, n, beforeHandoff)
	if err != nil && ctx.Err() != nil && !errors.Is(err, port.ErrEmailRejected) {
		return ctx.Err()
	}
	return err
}

func smtpExchange(ctx context.Context, conn net.Conn, cfg *tls.Config, d alert.Destination, n alert.Notification, beforeHandoff func(context.Context) error) error {
	client, err := smtp.NewClient(conn, d.SMTPHost)
	if err != nil {
		return errors.New("SMTP greeting or TLS verification failed")
	}
	defer client.Close()
	if d.SMTPMode == "starttls" {
		ok, _ := client.Extension("STARTTLS")
		if !ok || client.StartTLS(cfg) != nil {
			return errors.New("SMTP server did not establish STARTTLS")
		}
	}
	if d.SMTPUser != "" {
		auth := smtp.PlainAuth("", d.SMTPUser, d.SMTPPassword, d.SMTPHost)
		if err := client.Auth(auth); err != nil {
			return errors.New("SMTP authentication failed")
		}
	}
	if err := client.Mail(d.From); err != nil {
		return errors.New("SMTP sender was rejected")
	}
	if err := client.Rcpt(d.To); err != nil {
		return errors.New("SMTP recipient was rejected")
	}
	data, err := client.Data()
	if err != nil {
		return errors.New("SMTP server refused message data")
	}
	if _, err = io.WriteString(data, emailMessage(d, n)); err != nil {
		return errors.New("SMTP message write failed")
	}
	if err = client.Text.W.Flush(); err != nil {
		return errors.New("SMTP message write failed")
	}
	// Closing data writes the terminator. Until the durable mark succeeds,
	// abort by closing the socket directly, leaving the message incomplete.
	if err := beforeHandoff(ctx); err != nil {
		return err
	}
	if err := data.Close(); err != nil {
		reply, ok := errors.AsType[*textproto.Error](err)
		if !ok {
			return errors.New("SMTP acknowledgement unavailable")
		}
		switch reply.Code / 100 {
		case 4, 5:
			return port.ErrEmailRejected
		case 2: // net/smtp expects exactly 250. Other positive completions also accept DATA.
		default:
			return errors.New("unexpected SMTP acknowledgement")
		}
	}
	// The final DATA reply acknowledges delivery even if QUIT fails.
	client.Quit()
	return nil
}

func emailMessage(d alert.Destination, n alert.Notification) string {
	headers := fmt.Sprintf("From: %s\r\nTo: %s\r\nDate: %s\r\nMessage-ID: %s\r\nSubject: Ometsuke alert\r\nContent-Type: text/plain; charset=us-ascii\r\n",
		d.From, d.To, n.ObservedAt.UTC().Format(time.RFC1123Z), n.EmailMessageID())
	return headers + "\r\n" + strings.ReplaceAll(notificationText(n), "\n", "\r\n") + "\r\n"
}
