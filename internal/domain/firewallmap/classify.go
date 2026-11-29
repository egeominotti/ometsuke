package firewallmap

import (
	"net/netip"
	"strconv"
	"strings"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func parseEndpoint(args []string) (string, int) {
	for _, raw := range args {
		s := strings.TrimSpace(raw)
		if s == "" {
			continue
		}
		if _, after, ok := strings.Cut(s, "->"); ok {
			s = strings.TrimSpace(after)
		}
		for tok := range strings.FieldsSeq(s) {
			tok = strings.Trim(tok, ",()[]")
			if idx := strings.LastIndex(tok, ":"); idx > 0 {
				hostPart := strings.Trim(tok[:idx], "[]")
				portPart := tok[idx+1:]
				if p, err := strconv.Atoi(portPart); err == nil && p >= 0 && p <= 65535 {
					if _, err := netip.ParseAddr(hostPart); err == nil {
						return hostPart, p
					}
				}
			}
		}
	}
	return "", 0
}

func classifyDest(addr string, port int) string {
	if addr == "169.254.169.254" || addr == "169.254.170.2" || addr == "100.100.100.200" {
		return "cloud-imds"
	}
	if port == 3333 || port == 4444 || port == 5555 || port == 14433 || port == 14444 {
		return "c2-stratum"
	}
	if port == 22 || port == 2222 {
		return "ssh-lateral"
	}
	if addr == "127.0.0.1" || addr == "::1" || strings.HasPrefix(addr, "127.") {
		return "loopback"
	}
	if ip, err := netip.ParseAddr(addr); err == nil && ip.IsPrivate() {
		return "private-lan"
	}
	if addr == "socket" || addr == "" {
		return "kernel-sock"
	}
	return "external"
}

func classifyVerdict(e ledger.Entry, addr string, port int) Verdict {
	if e.Action == ledger.ActionSigkill || e.Action == ledger.ActionOverride {
		return VerdictBlocked
	}
	pol := strings.ToLower(e.Policy)
	if strings.Contains(pol, "metadata") || strings.Contains(pol, "reverse-shell") || strings.Contains(pol, "miner") || strings.Contains(pol, "anomalous") || strings.Contains(pol, "raw-socket") {
		return VerdictFlagged
	}
	cls := classifyDest(addr, port)
	if cls == "cloud-imds" || cls == "c2-stratum" {
		return VerdictFlagged
	}
	return VerdictObserved
}

func verdictRank(v Verdict) int {
	switch v {
	case VerdictBlocked:
		return 4
	case VerdictFlagged:
		return 3
	case VerdictObserved:
		return 2
	default:
		return 1
	}
}
