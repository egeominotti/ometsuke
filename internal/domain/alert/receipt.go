package alert

import (
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// DeliveryStatus records the outcome and retry schedule of one destination.
type DeliveryStatus struct {
	State       State
	Attempts    int
	NextAttempt time.Time
}

type Receipt struct {
	Channel Channel
	DeliveryStatus
	// AttemptRevision is the email destination revision at an uncertain handoff.
	AttemptRevision string
}

type Delivery struct {
	Notification
	Receipt
}

func (c Channel) Label() string {
	switch c {
	case Webhook:
		return "Webhook"
	case Email:
		return "Email"
	case Telegram:
		return "Telegram"
	case Slack:
		return "Slack"
	case PagerDuty:
		return "PagerDuty"
	case Syslog:
		return "Syslog"
	case OTLP:
		return "OTLP"
	default:
		return ""
	}
}

func Channels() [7]Channel {
	return [7]Channel{Webhook, Email, Telegram, Slack, PagerDuty, Syslog, OTLP}
}

func (n Notification) EmailMessageID() string { return "<" + n.ID + "@ometsuke.localhost>" }

// EmailHandoff is persisted immediately before sending SMTP's DATA terminator.
// A restart can only send pending receipts, so an interrupted handoff stays held.
func (r Receipt) EmailHandoff(revision string) Receipt {
	r.State = Uncertain
	r.Attempts++
	r.AttemptRevision = revision
	r.NextAttempt = time.Time{}
	return r
}

// ResolveEmail applies the operator's finding about the original relay.
func (r Receipt) ResolveEmail(resolution string, enabled bool, currentRevision string, now time.Time) (Receipt, error) {
	if r.Channel != Email || r.State != Uncertain {
		return r, errs.Conflict("Email receipt has changed", "Refresh Alert and review the current receipt.")
	}
	switch resolution {
	case "delivered":
		r.State = Delivered
	case "failed":
		r.State = Failed
	case "retry":
		if !enabled || r.AttemptRevision != currentRevision {
			return r, errs.Conflict("Email destination has changed", "Retry requires the same enabled destination that handled the original attempt.")
		}
		r.State, r.NextAttempt = Pending, now
	default:
		return r, errs.Invalid("Unknown email resolution", "Choose delivered, failed or retry.")
	}
	r.AttemptRevision = ""
	return r, nil
}

// CompleteReceipts builds a stable public view, including the original webhook
// state and the channels that had no subscription when the alert was recorded.
func (r *Record) CompleteReceipts() {
	extra := r.Deliveries
	r.Deliveries = []Receipt{{Channel: Webhook, DeliveryStatus: r.DeliveryStatus}}
	all := Channels()
	for _, channel := range all[1:] {
		receipt := Receipt{Channel: channel, State: Disabled}
		for _, stored := range extra {
			if stored.Channel == channel {
				receipt = stored
				break
			}
		}
		r.Deliveries = append(r.Deliveries, receipt)
	}
}

// Settle records a known outcome against the receipt as it stood before the attempt.
func (r *DeliveryStatus) Settle(success bool, now time.Time) {
	r.Attempts++
	r.NextAttempt = time.Time{}
	switch {
	case success:
		r.State = Delivered
	case r.Attempts >= 5:
		r.State = Failed
	default:
		r.NextAttempt = now.Add(time.Second << (r.Attempts - 1))
	}
}
