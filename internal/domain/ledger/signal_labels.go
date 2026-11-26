package ledger

func SignalTitle(kind SignalKind) string {
	switch kind {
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
	case SignalTemporaryTCP, SignalCredentialOpen:
		return SeverityHigh
	case SignalTemporaryExec:
		return SeverityMedium
	default:
		return 0
	}
}
