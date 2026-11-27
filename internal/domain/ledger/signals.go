package ledger

import (
	"cmp"
	"path"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type SignalKind string

const (
	SignalTemporaryTCP   SignalKind = "temporary-exec-tcp"
	SignalCredentialOpen SignalKind = "credential-file-open"
	SignalTemporaryExec  SignalKind = "temporary-exec"
)

// ThreatSignal is a bounded review lead with the entries that support it.
type ThreatSignal struct {
	Kind    SignalKind
	Target  string
	At      time.Time
	Entries []EntryID
}

// ID names the exact observation set, including the connection in a correlated signal.
func (s ThreatSignal) ID() string {
	var id strings.Builder
	id.WriteString(string(s.Kind))
	for _, entry := range s.Entries {
		id.WriteByte('-')
		id.WriteString(string(entry))
	}
	return id.String()
}

func (s ThreatSignal) Activity() string {
	if s.Kind == SignalCredentialOpen {
		return "files"
	}
	return "connections"
}

// WatchTarget returns only an exact observable path suitable for the corresponding
// local monitoring template. Missing or incomplete path data cannot bind a watch.
func WatchTarget(e Entry) (activity, target string) {
	maxBytes := 255
	switch {
	case e.Kind == KindExec || e.Kind == KindKprobe && e.Hook == "tcp_connect":
		activity, target = "connections", e.Process.Binary
	case e.Kind == KindKprobe && e.Hook == "security_file_open" && e.ResolvedFileOpen && len(e.Args) > 0:
		activity, target, maxBytes = "files", e.Args[0], 4096
	default:
		return "", ""
	}
	if !validWatchPath(target, maxBytes) {
		return "", ""
	}
	for _, gap := range e.Gaps {
		switch gap {
		case GapTruncated, GapProcessUnknown, GapReadError:
			return "", ""
		}
	}
	return activity, target
}

func validWatchPath(target string, maxBytes int) bool {
	return path.IsAbs(target) && target != "/" && path.Clean(target) == target && len(target) <= maxBytes && utf8.ValidString(target) && !strings.ContainsFunc(target, func(r rune) bool { return !unicode.IsPrint(r) })
}

func temporaryBinary(target string) bool {
	return strings.HasPrefix(target, "/tmp/") || strings.HasPrefix(target, "/var/tmp/") || strings.HasPrefix(target, "/dev/shm/")
}

type observedProcess struct {
	node       string
	exec       ExecID
	executable string
}

// SignalCandidate identifies the role an entry can play in ThreatSignals.
// SignalTemporaryTCP denotes a connection observation that still needs a start.
func SignalCandidate(e Entry) SignalKind {
	if e.Node == "" || e.Process.ExecID == "" {
		return ""
	}
	switch {
	case e.Kind == KindExec:
		if !temporaryBinary(e.Process.Binary) {
			return ""
		}
	case e.Kind == KindKprobe && e.Hook == "tcp_connect":
		if !temporaryBinary(e.Process.Binary) {
			return ""
		}
	case e.Kind == KindKprobe && e.Hook == "security_file_open":
		if !e.ResolvedFileOpen || len(e.Args) == 0 || (e.Args[0] != "/etc/shadow" && e.Args[0] != "/etc/gshadow") {
			return ""
		}
	default:
		return ""
	}
	activity, target := WatchTarget(e)
	if target == "" || slices.Contains(e.Gaps, GapFromProcfs) {
		return ""
	}
	if activity == "files" {
		return SignalCredentialOpen
	}
	if e.Kind == KindExec {
		return SignalTemporaryExec
	}
	return SignalTemporaryTCP
}

func signalPriority(k SignalKind) int {
	switch k {
	case SignalTemporaryTCP:
		return 0
	case SignalCredentialOpen:
		return 1
	default:
		return 2
	}
}

// ThreatSignals correlates recorded observations by host, execution identity,
// binary and order. The newest matching connection is enough to support a
// lead. No inferred connection success or file contents are part of the rule.
func ThreatSignals(entries []Entry) []ThreatSignal {
	if len(entries) == 1 {
		e := entries[0]
		switch SignalCandidate(e) {
		case SignalCredentialOpen:
			return []ThreatSignal{{SignalCredentialOpen, e.Args[0], e.At, []EntryID{e.ID}}}
		case SignalTemporaryExec:
			return []ThreatSignal{{SignalTemporaryExec, e.Process.Binary, e.At, []EntryID{e.ID}}}
		default:
			return nil
		}
	}
	var connections map[observedProcess]Entry
	var starts, files []Entry
	for _, e := range entries {
		switch SignalCandidate(e) {
		case SignalCredentialOpen:
			files = append(files, e)
			continue
		case SignalTemporaryExec:
			starts = append(starts, e)
			continue
		case SignalTemporaryTCP:
		default:
			continue
		}
		if connections == nil {
			connections = make(map[observedProcess]Entry)
		}
		k := observedProcess{e.Node, e.Process.ExecID, e.Process.Binary}
		last, ok := connections[k]
		if !ok || e.At.After(last.At) || e.At.Equal(last.At) && e.ID > last.ID {
			connections[k] = e
		}
	}
	if len(starts) == 0 && len(files) == 0 {
		return nil
	}
	signals := make([]ThreatSignal, 0, len(starts)+len(files))
	for _, e := range starts {
		s := ThreatSignal{SignalTemporaryExec, e.Process.Binary, e.At, []EntryID{e.ID}}
		if later, ok := connections[observedProcess{e.Node, e.Process.ExecID, e.Process.Binary}]; ok && later.At.After(e.At) {
			s.Kind, s.At, s.Entries = SignalTemporaryTCP, later.At, []EntryID{e.ID, later.ID}
		}
		signals = append(signals, s)
	}
	for _, e := range files {
		signals = append(signals, ThreatSignal{SignalCredentialOpen, e.Args[0], e.At, []EntryID{e.ID}})
	}
	if len(signals) > 1 {
		slices.SortFunc(signals, func(a, b ThreatSignal) int {
			return cmp.Or(cmp.Compare(signalPriority(a.Kind), signalPriority(b.Kind)), b.At.Compare(a.At), strings.Compare(a.ID(), b.ID()))
		})
	}
	return signals
}
