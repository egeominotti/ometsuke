// Package alert defines a recorded anomaly and the small, fixed notification
// that can leave the host. Local evidence stays in the ledger.
package alert

import (
	"crypto/sha256"
	"encoding/hex"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type State string

const (
	Disabled  State = "disabled"
	Pending   State = "pending"
	Uncertain State = "uncertain"
	Delivered State = "delivered"
	Failed    State = "failed"
)

type Notification struct {
	ID         string
	Kind       ledger.SignalKind
	ObservedAt time.Time
}

var alertID = regexp.MustCompile(`^[0-9a-f]{64}$`)

// ValidID recognizes the SHA-256 IDs generated for signal and egress alerts.
func ValidID(id string) bool { return alertID.MatchString(id) }

type Record struct {
	Egress *EgressEvidence
	Notification
	EvidenceIDs    []ledger.EntryID
	DeliveryStatus // legacy webhook receipt
	Deliveries     []Receipt
}

func FromSignal(signal ledger.ThreatSignal, enabled bool) Record {
	// Every further connection from this execution supports the same notification.
	// The original pair remains available locally even if ThreatSignals later
	// presents a newer connection as evidence in its interactive window.
	identity := signal
	if signal.Kind == ledger.SignalTemporaryTCP && len(signal.Entries) > 1 {
		identity.Entries = signal.Entries[:1]
	}
	sum := sha256.Sum256([]byte(identity.ID()))
	state := Disabled
	if enabled {
		state = Pending
	}
	return Record{Notification: Notification{hex.EncodeToString(sum[:]), signal.Kind, signal.At.UTC()},
		EvidenceIDs: signal.Entries, State: state}
}

// DestinationHost validates a private webhook URL and returns only the
// authority safe to show in the console. Never include the input in errors.
func DestinationHost(raw string) (string, error) {
	u, err := url.Parse(raw)
	invalid := errs.Invalid("Invalid webhook destination", "Use an HTTPS URL or an HTTP URL with a literal loopback IP address.")
	if err != nil || len(raw) > 4096 || u.Hostname() == "" || u.User != nil || strings.Contains(raw, "#") || strings.HasSuffix(u.Host, ":") {
		return "", invalid
	}
	if port := u.Port(); port != "" {
		n, err := strconv.ParseUint(port, 10, 16)
		if err != nil || n == 0 {
			return "", invalid
		}
	}
	if u.Scheme != "https" {
		ip, err := netip.ParseAddr(u.Hostname())
		if u.Scheme != "http" || err != nil || !ip.IsLoopback() || ip.Zone() != "" {
			return "", invalid
		}
	}
	return u.Hostname(), nil
}
