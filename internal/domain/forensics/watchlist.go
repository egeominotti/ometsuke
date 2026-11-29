package forensics

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// WatchlistItem is one operator-managed persistent threat-intelligence indicator.
type WatchlistItem struct {
	ID        int64     `json:"id"`
	Kind      string    `json:"kind"` // ip | port | sha256 | domain | pattern
	Value     string    `json:"value"`
	Label     string    `json:"label"`
	Severity  string    `json:"severity"` // critical | high | medium | low
	MITRE     string    `json:"mitre"`
	Source    string    `json:"source"`
	CreatedAt time.Time `json:"created_at"`
}

// ValidateWatchlistItem normalizes and checks an indicator before storage.
func ValidateWatchlistItem(in WatchlistItem) (WatchlistItem, error) {
	in.Kind = strings.ToLower(strings.TrimSpace(in.Kind))
	in.Value = strings.TrimSpace(in.Value)
	in.Label = strings.TrimSpace(in.Label)
	in.Severity = strings.ToLower(strings.TrimSpace(in.Severity))
	in.MITRE = strings.TrimSpace(in.MITRE)
	in.Source = strings.TrimSpace(in.Source)
	if in.Severity == "" {
		in.Severity = "high"
	}
	switch in.Severity {
	case "critical", "high", "medium", "low":
	default:
		return WatchlistItem{}, fmt.Errorf("invalid severity %q", in.Severity)
	}
	if in.Value == "" || len(in.Value) > 256 {
		return WatchlistItem{}, fmt.Errorf("indicator value must be 1..256 characters")
	}
	switch in.Kind {
	case "ip":
		if net.ParseIP(in.Value) == nil {
			return WatchlistItem{}, fmt.Errorf("invalid IP indicator %q", in.Value)
		}
	case "port":
		p, err := strconv.Atoi(in.Value)
		if err != nil || p < 1 || p > 65535 {
			return WatchlistItem{}, fmt.Errorf("invalid port indicator %q", in.Value)
		}
		in.Value = strconv.Itoa(p)
	case "sha256":
		in.Value = strings.ToLower(in.Value)
		if len(in.Value) < 12 || len(in.Value) > 64 || !isHex(in.Value) {
			return WatchlistItem{}, fmt.Errorf("sha256 indicator must be 12..64 hex characters")
		}
	case "domain", "pattern":
		in.Value = strings.ToLower(in.Value)
	default:
		return WatchlistItem{}, fmt.Errorf("unsupported indicator kind %q (expected ip, port, sha256, domain, pattern)", in.Kind)
	}
	if in.Label == "" {
		in.Label = fmt.Sprintf("Watchlist %s: %s", in.Kind, in.Value)
	}
	if in.Source == "" {
		in.Source = "operator"
	}
	if in.MITRE == "" {
		in.MITRE = "T1071"
	}
	return in, nil
}

func isHex(s string) bool {
	for _, r := range s {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f')) {
			return false
		}
	}
	return true
}

var (
	stixIPRe     = regexp.MustCompile(`ipv4-addr:value\s*=\s*'([^']+)'`)
	stixDomainRe = regexp.MustCompile(`domain-name:value\s*=\s*'([^']+)'`)
	stixHashRe   = regexp.MustCompile(`SHA-256'\s*=\s*'([0-9a-fA-F]{12,64})'`)
)

// ParseWatchlistImport parses CSV, JSON array, or STIX 2.1 bundle text into validated WatchlistItems.
func ParseWatchlistImport(format, content, defaultSource string) ([]WatchlistItem, error) {
	format = strings.ToLower(strings.TrimSpace(format))
	content = strings.TrimSpace(content)
	if content == "" {
		return nil, fmt.Errorf("empty import payload")
	}
	if defaultSource == "" {
		defaultSource = "import"
	}
	if format == "" {
		if strings.HasPrefix(content, "{") {
			format = "stix"
		} else if strings.HasPrefix(content, "[") {
			format = "json"
		} else {
			format = "csv"
		}
	}

	var raw []WatchlistItem
	switch format {
	case "json":
		if err := json.Unmarshal([]byte(content), &raw); err != nil {
			return nil, fmt.Errorf("parse JSON watchlist: %w", err)
		}
	case "stix":
		var bundle struct {
			Objects []struct {
				Type    string `json:"type"`
				Name    string `json:"name"`
				Pattern string `json:"pattern"`
			} `json:"objects"`
		}
		if err := json.Unmarshal([]byte(content), &bundle); err != nil {
			return nil, fmt.Errorf("parse STIX 2.1 bundle: %w", err)
		}
		for _, o := range bundle.Objects {
			if o.Type != "indicator" || o.Pattern == "" {
				continue
			}
			for _, m := range stixIPRe.FindAllStringSubmatch(o.Pattern, -1) {
				raw = append(raw, WatchlistItem{Kind: "ip", Value: m[1], Label: o.Name, Severity: "high", Source: "stix-2.1"})
			}
			for _, m := range stixDomainRe.FindAllStringSubmatch(o.Pattern, -1) {
				raw = append(raw, WatchlistItem{Kind: "domain", Value: m[1], Label: o.Name, Severity: "high", Source: "stix-2.1"})
			}
			for _, m := range stixHashRe.FindAllStringSubmatch(o.Pattern, -1) {
				raw = append(raw, WatchlistItem{Kind: "sha256", Value: m[1], Label: o.Name, Severity: "critical", Source: "stix-2.1"})
			}
		}
	case "csv":
		r := csv.NewReader(strings.NewReader(content))
		r.FieldsPerRecord = -1
		r.Comment = '#'
		rows, err := r.ReadAll()
		if err != nil {
			return nil, fmt.Errorf("parse CSV watchlist: %w", err)
		}
		for i, row := range rows {
			if len(row) < 2 {
				continue
			}
			if i == 0 && strings.EqualFold(strings.TrimSpace(row[0]), "kind") {
				continue
			}
			item := WatchlistItem{Kind: row[0], Value: row[1], Source: defaultSource}
			if len(row) >= 3 {
				item.Label = row[2]
			}
			if len(row) >= 4 {
				item.Severity = row[3]
			}
			if len(row) >= 5 {
				item.MITRE = row[4]
			}
			raw = append(raw, item)
		}
	default:
		return nil, fmt.Errorf("unsupported watchlist format %q", format)
	}

	out := make([]WatchlistItem, 0, len(raw))
	for _, r := range raw {
		if r.Source == "" {
			r.Source = defaultSource
		}
		v, err := ValidateWatchlistItem(r)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
		if len(out) >= 500 {
			break
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no valid indicators found in %s payload", format)
	}
	return out, nil
}

// MergeWatchlistIntoQuery augments an operator IOCQuery with persistent SQLite watchlist entries.
func MergeWatchlistIntoQuery(q IOCQuery, items []WatchlistItem) IOCQuery {
	for _, it := range items {
		switch it.Kind {
		case "ip":
			q.IPs = append(q.IPs, it.Value)
		case "port":
			if p, err := strconv.Atoi(it.Value); err == nil {
				q.Ports = append(q.Ports, p)
			}
		case "sha256":
			q.Hashes = append(q.Hashes, it.Value)
		case "domain", "pattern":
			q.Patterns = append(q.Patterns, it.Value)
		}
	}
	return q
}

// MatchEntryAgainstWatchlist checks one live ledger entry during ingestion for instant alerting.
func MatchEntryAgainstWatchlist(e ledger.Entry, items []WatchlistItem) []IOCMatch {
	if len(items) == 0 {
		return nil
	}
	blob := strings.ToLower(e.Process.Binary + " " + e.Process.Args + " " + e.Hook + " " + strings.Join(e.Args, " "))
	var matches []IOCMatch
	for _, it := range items {
		hit := false
		switch it.Kind {
		case "ip", "domain", "pattern":
			hit = strings.Contains(blob, strings.ToLower(it.Value))
		case "port":
			hit = strings.Contains(blob, ":"+it.Value) || strings.Contains(blob, "port="+it.Value) || strings.Contains(blob, " "+it.Value)
		}
		if hit {
			matches = append(matches, IOCMatch{
				RuleID:     fmt.Sprintf("WL-%d", it.ID),
				Indicator:  it.Value,
				Kind:       it.Kind,
				Source:     "ledger-realtime",
				Severity:   it.Severity,
				MITRE:      it.MITRE,
				Title:      it.Label,
				Subject:    fmt.Sprintf("pid %d · %s", e.Process.PID, e.Process.Binary),
				Evidence:   truncateEv(blob),
				ObservedAt: e.At,
			})
		}
	}
	return matches
}
