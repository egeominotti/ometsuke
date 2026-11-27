package alert

import (
	"net/mail"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

type Channel string

const (
	Webhook  Channel = "webhook"
	Email    Channel = "email"
	Telegram Channel = "telegram"
)

// Destination contains private routing information. DisplayHost is its public projection.
type Destination struct {
	Channel                                    Channel
	WebhookURL                                 string
	SMTPHost, SMTPMode, SMTPUser, SMTPPassword string
	SMTPPort                                   int
	From, To                                   string
	BotToken, ChatID                           string
}

const TelegramHost = "api.telegram.org"

var (
	dnsLabel    = regexp.MustCompile(`^[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`)
	botToken    = regexp.MustCompile(`^[1-9][0-9]{0,19}:[a-zA-Z0-9_-]{1,128}$`)
	channelName = regexp.MustCompile(`^@[a-zA-Z][a-zA-Z0-9_]{0,31}$`)
)

func (d Destination) Validate() error {
	switch d.Channel {
	case Webhook:
		_, err := DestinationHost(d.WebhookURL)
		return err
	case Email:
		return d.validateEmail()
	case Telegram:
		if !botToken.MatchString(d.BotToken) {
			return errs.Invalid("Invalid Telegram bot token", "Enter the token issued by BotFather.")
		}
		id, err := strconv.ParseInt(d.ChatID, 10, 64)
		if !channelName.MatchString(d.ChatID) && (err != nil || id == 0 || strconv.FormatInt(id, 10) != d.ChatID) {
			return errs.Invalid("Invalid Telegram chat ID", "Enter a numeric chat ID or an @channel username.")
		}
		return nil
	default:
		return errs.Invalid("Unknown delivery channel", "Choose webhook, email or Telegram.")
	}
}

func (d Destination) validateEmail() error {
	ip, err := netip.ParseAddr(d.SMTPHost)
	if !(err == nil && ip.Zone() == "" || validDNSHost(d.SMTPHost)) || d.SMTPPort < 1 || d.SMTPPort > 65535 {
		return errs.Invalid("Invalid SMTP server", "Enter a hostname or IP address and a TCP port from 1 to 65535.")
	}
	switch d.SMTPMode {
	case "tls", "starttls":
	case "loopback":
		if !ip.IsLoopback() || d.SMTPUser != "" || d.SMTPPassword != "" {
			return errs.Invalid("Invalid local SMTP relay", "Use a literal loopback IP without authentication.")
		}
	default:
		return errs.Invalid("Invalid SMTP security mode", "Choose STARTTLS, implicit TLS or a local loopback relay.")
	}
	if (d.SMTPUser == "") != (d.SMTPPassword == "") || len(d.SMTPUser) > 1024 || len(d.SMTPPassword) > 4096 ||
		strings.ContainsFunc(d.SMTPUser, unicode.IsControl) || strings.ContainsFunc(d.SMTPPassword, unicode.IsControl) {
		return errs.Invalid("Invalid SMTP credentials", "Set both the username and password, or leave both empty for a relay.")
	}
	if !validMailbox(d.From) || !validMailbox(d.To) {
		return errs.Invalid("Invalid email address", "Enter one plain email address each for the sender and recipient.")
	}
	return nil
}

func validDNSHost(host string) bool {
	if len(host) == 0 || len(host) > 253 {
		return false
	}
	for label := range strings.SplitSeq(strings.TrimSuffix(host, "."), ".") {
		if !dnsLabel.MatchString(label) {
			return false
		}
	}
	return true
}

func validMailbox(s string) bool {
	if len(s) > 254 || strings.ContainsFunc(s, func(r rune) bool { return r <= ' ' || r >= 127 }) {
		return false
	}
	a, err := mail.ParseAddress(s)
	return err == nil && a.Name == "" && a.Address == s
}

func (d Destination) DisplayHost() string {
	if d.Validate() != nil {
		return ""
	}
	switch d.Channel {
	case Webhook:
		host, _ := DestinationHost(d.WebhookURL)
		return host
	case Email:
		return d.SMTPHost
	case Telegram:
		return TelegramHost
	}
	return ""
}
