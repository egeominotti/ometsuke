package assist

import (
	"cmp"
	"context"
	"crypto/sha256"
	"fmt"
	"path"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

const watchWindow = 128

type watchKey struct{ activity, path string }
type observation struct{ probes, executions, snapshots int }

func watchFacts(ctx context.Context, r port.Repos, q *Request) ([]fact, error) {
	observed := map[watchKey]observation{}
	var keys []watchKey
	// Read one chronological page so rare or absent event kinds cost the same
	// as common ones, using the ledger's existing time index.
	page, err := r.Entries().List(ctx, ledger.Query{Limit: watchWindow})
	if err != nil {
		return nil, err
	}
	eligible := 0
	for _, e := range page.Entries {
		if e.Kind != ledger.KindKprobe && e.Kind != ledger.KindExec {
			continue
		}
		eligible++
		k := watchTarget(e)
		if k.path == "" {
			continue
		}
		count, ok := observed[k]
		if !ok {
			keys = append(keys, k)
		}
		switch {
		case e.Kind == ledger.KindKprobe:
			count.probes++
		case slices.Contains(e.Gaps, ledger.GapFromProcfs):
			count.snapshots++
		default:
			count.executions++
		}
		observed[k] = count
	}
	target, question, err := localTarget(q.Question, keys)
	if err != nil {
		return nil, err
	}
	q.Question = question
	activity := ""
	if q.DraftPolicy || target != "" {
		activity, err = requestedActivity(question)
		if err != nil {
			return nil, err
		}
	}
	keys = slices.DeleteFunc(keys, func(k watchKey) bool {
		return (target != "" && k.path != target) || (activity != "" && activity != k.activity)
	})
	if len(keys) == 0 && (q.DraftPolicy || target != "") {
		return nil, errs.Conflict("No matching watch candidate was observed", fmt.Sprintf("Choose a file-open target or executable observed in the latest %d ledger entries.", watchWindow))
	}
	if target != "" && len(keys) > 1 {
		return nil, errs.Conflict("Choose what to monitor for this path", "Specify file opens or TCP connections.")
	}
	if eligible == 0 {
		return nil, nil
	}
	// Prefer direct probe evidence. Exec and procfs observations can justify a
	// future watch, but do not establish that a connection happened.
	slices.SortStableFunc(keys, func(a, b watchKey) int {
		x, y := observed[a], observed[b]
		return cmp.Or(cmp.Compare(y.probes, x.probes), cmp.Compare(y.executions+y.snapshots, x.executions+x.snapshots))
	})
	var facts []fact
	for i, k := range keys[:min(6, len(keys))] {
		count := observed[k]
		action := "file-open observations for the same file"
		if k.activity == "connections" {
			action = "TCP connection observations for the same executable"
		}
		public := fmt.Sprintf("Watch candidate %d: %d %s.", i+1, count.probes, action)
		if count.probes == 0 {
			var evidence []string
			if count.executions > 0 {
				evidence = append(evidence, fmt.Sprintf("%d recorded process starts", count.executions))
			}
			if count.snapshots > 0 {
				evidence = append(evidence, fmt.Sprintf("%d process snapshot records", count.snapshots))
			}
			public = fmt.Sprintf("Watch candidate %d: %s for the same executable. A TCP watch would observe future connections, and no TCP connection is established by this observation.", i+1, strings.Join(evidence, " and "))
		}
		sum := sha256.Sum256([]byte(k.activity + "\x00" + k.path))
		facts = append(facts, fact{public: public, label: public + " Local path: " + k.path, draft: &Draft{Activity: k.activity, Name: fmt.Sprintf("watch-%s-%x", k.activity, sum[:5]), Path: k.path}})
	}
	return append(facts, reading("Of the latest %d ledger entries, %d were executable observations or kernel probe entries. The request matched %d exact watch candidates.", len(page.Entries), eligible, len(keys))), nil
}

func watchTarget(e ledger.Entry) watchKey {
	var k watchKey
	maxBytes := 255
	switch {
	case e.Kind == ledger.KindExec || e.Hook == "tcp_connect":
		k = watchKey{"connections", e.Process.Binary}
	case e.Hook == "security_file_open" && len(e.Args) > 0:
		k = watchKey{"files", e.Args[0]}
		maxBytes = 4096
	default:
		return watchKey{}
	}
	if slices.ContainsFunc(e.Gaps, func(g ledger.Gap) bool {
		return g == ledger.GapTruncated || g == ledger.GapProcessUnknown || g == ledger.GapReadError
	}) || !path.IsAbs(k.path) || k.path == "/" || path.Clean(k.path) != k.path || len(k.path) > maxBytes || !utf8.ValidString(k.path) || strings.ContainsFunc(k.path, func(r rune) bool { return !unicode.IsPrint(r) }) {
		return watchKey{}
	}
	return k
}
