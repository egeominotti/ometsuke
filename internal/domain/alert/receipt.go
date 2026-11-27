package alert

import "time"

// DeliveryStatus records the outcome and retry schedule of one destination.
type DeliveryStatus struct {
	State       State
	Attempts    int
	NextAttempt time.Time
}

type Receipt struct {
	Channel Channel
	DeliveryStatus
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
	default:
		return ""
	}
}

func Channels() [3]Channel { return [3]Channel{Webhook, Email, Telegram} }

// CompleteReceipts builds a stable public view, including the original webhook
// state and the channels that had no subscription when the alert was recorded.
func (r *Record) CompleteReceipts() {
	extra := r.Deliveries
	r.Deliveries = []Receipt{{Channel: Webhook, DeliveryStatus: r.DeliveryStatus}}
	for _, channel := range []Channel{Email, Telegram} {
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

// Settle records a completed attempt. An interrupted exchange is replayed with
// the same ID, so a receiver can deduplicate a delivery whose reply was lost.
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
