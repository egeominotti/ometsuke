package ledger

const (
	SignalEgressOutside SignalKind = "workload-egress-outside"
	SignalEgressDenied  SignalKind = "workload-egress-denied"
)

func SignalTitle(kind SignalKind) string {
	switch kind {
	case SignalEgressOutside:
		return "Workload TCP attempt outside its observed allowlist"
	case SignalEgressDenied:
		return "Outside-policy TCP destination with a recorded refusal"
	case SignalTemporaryTCP:
		return "Temporary executable followed by a TCP connection attempt"
	case SignalCredentialOpen:
		return "File-open observation for a protected account database"
	case SignalTemporaryExec:
		return "Program started from a temporary directory"
	default:
		return ""
	}
}

// SignalSeverity ranks a rule's review priority independently of raw event tags.
func SignalSeverity(kind SignalKind) Severity {
	switch kind {
	case SignalTemporaryTCP, SignalCredentialOpen, SignalEgressDenied:
		return SeverityHigh
	case SignalTemporaryExec, SignalEgressOutside:
		return SeverityMedium
	default:
		return 0
	}
}
