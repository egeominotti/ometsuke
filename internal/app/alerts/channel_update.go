package alerts

import (
	"strings"

	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func (u ChannelUpdate) apply(dest alert.Destination) (alert.Destination, error) {
	webhook := u.WebhookURL != nil
	email := u.SMTPHost != nil || u.SMTPPort != nil || u.SMTPMode != nil || u.SMTPUser != nil || u.SMTPPassword != nil || u.From != nil || u.To != nil
	telegram := u.BotToken != nil || u.ChatID != nil
	slack := u.SlackWebhookURL != nil
	pagerduty := u.PagerDutyRoutingKey != nil || u.PagerDutyEndpoint != nil
	syslog := u.SyslogHost != nil || u.SyslogPort != nil || u.SyslogTLS != nil
	otlp := u.OTLPEndpoint != nil || u.OTLPBearerToken != nil
	if (dest.Channel != alert.Webhook && webhook) ||
		(dest.Channel != alert.Email && email) ||
		(dest.Channel != alert.Telegram && telegram) ||
		(dest.Channel != alert.Slack && slack) ||
		(dest.Channel != alert.PagerDuty && pagerduty) ||
		(dest.Channel != alert.Syslog && syslog) ||
		(dest.Channel != alert.OTLP && otlp) {
		return dest, errs.Invalid("Invalid channel fields", "Send only the settings for this channel.")
	}
	empty := alert.Destination{Channel: dest.Channel}
	if u.Remove {
		if u.Enabled || webhook || email || telegram || slack || pagerduty || syslog || otlp {
			return dest, errs.Invalid("Invalid removal", "Disable delivery and omit the destination fields when removing it.")
		}
		return empty, nil
	}

	// A stored password belongs to its original SMTP authority. A partial edit
	// may retain one at that authority, or explicitly replace or clear it.
	if dest.SMTPPassword != "" && u.SMTPPassword == nil {
		hostChanged := u.SMTPHost != nil && !strings.EqualFold(dest.SMTPHost, *u.SMTPHost)
		portChanged := u.SMTPPort != nil && dest.SMTPPort != *u.SMTPPort
		if hostChanged || portChanged {
			return dest, errs.Invalid("SMTP relay changed", "Re-enter the password for the new host or port, or clear both credentials for an unauthenticated relay.")
		}
	}
	if dest.OTLPBearerToken != "" && u.OTLPBearerToken == nil && u.OTLPEndpoint != nil && *u.OTLPEndpoint != dest.OTLPEndpoint {
		return dest, errs.Invalid("OTLP endpoint changed", "Re-enter the bearer token for the new endpoint, or clear it if the collector needs no token.")
	}
	if dest.PagerDutyRoutingKey != "" && u.PagerDutyRoutingKey == nil && u.PagerDutyEndpoint != nil && *u.PagerDutyEndpoint != dest.PagerDutyEndpoint {
		return dest, errs.Invalid("PagerDuty endpoint changed", "Re-enter the routing key for the new endpoint.")
	}

	retain(&dest.WebhookURL, u.WebhookURL)
	retain(&dest.SMTPHost, u.SMTPHost)
	retain(&dest.SMTPPort, u.SMTPPort)
	retain(&dest.SMTPMode, u.SMTPMode)
	retain(&dest.SMTPUser, u.SMTPUser)
	retain(&dest.SMTPPassword, u.SMTPPassword)
	retain(&dest.From, u.From)
	retain(&dest.To, u.To)
	retain(&dest.BotToken, u.BotToken)
	retain(&dest.ChatID, u.ChatID)
	retain(&dest.SlackWebhookURL, u.SlackWebhookURL)
	retain(&dest.PagerDutyRoutingKey, u.PagerDutyRoutingKey)
	retain(&dest.PagerDutyEndpoint, u.PagerDutyEndpoint)
	retain(&dest.SyslogHost, u.SyslogHost)
	retain(&dest.SyslogPort, u.SyslogPort)
	retain(&dest.SyslogTLS, u.SyslogTLS)
	retain(&dest.OTLPEndpoint, u.OTLPEndpoint)
	retain(&dest.OTLPBearerToken, u.OTLPBearerToken)
	if u.Enabled || dest != empty {
		return dest, dest.Validate()
	}
	return dest, nil
}

func retain[T any](target *T, update *T) {
	if update != nil {
		*target = *update
	}
}
