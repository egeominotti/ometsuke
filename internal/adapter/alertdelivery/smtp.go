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
	"strconv"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/alert"
)

func sendSMTP(parent context.Context, d alert.Destination, n alert.Notification, roots *x509.CertPool) error {
	ctx, cancel := context.WithTimeout(parent, deliveryTimeout)
	defer cancel()
	addr := net.JoinHostPort(d.SMTPHost, strconv.Itoa(d.SMTPPort))
	var dialer net.Dialer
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
	err = smtpExchange(conn, cfg, d, n)
	if err != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

func smtpExchange(conn net.Conn, cfg *tls.Config, d alert.Destination, n alert.Notification) error {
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
	if err = data.Close(); err != nil {
		return errors.New("SMTP server did not accept the message")
	}
	// The final DATA reply acknowledges delivery even if QUIT fails.
	client.Quit()
	return nil
}

func emailMessage(d alert.Destination, n alert.Notification) string {
	headers := fmt.Sprintf("From: %s\r\nTo: %s\r\nDate: %s\r\nMessage-ID: <%s@ometsuke.localhost>\r\nSubject: Ometsuke alert\r\nContent-Type: text/plain; charset=us-ascii\r\n",
		d.From, d.To, n.ObservedAt.UTC().Format(time.RFC1123Z), n.ID)
	return headers + "\r\n" + strings.ReplaceAll(notificationText(n), "\n", "\r\n") + "\r\n"
}
