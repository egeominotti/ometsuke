package porttest

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// The expressions of the shipped graph, graphs/exec-in-container.yaml. The
// graph file is their source; graphfile's tests check that these match it.
const (
	ExprEnter        = `event.kind == "exec" && process.container_id != ""`
	ExprWritablePath = `process.binary.startsWith("/tmp/") || process.binary.startsWith("/dev/shm/") || process.binary.startsWith("/var/tmp/")`
	ExprCalledOut    = `entries.exists(e, e.kind == "kprobe" && e.hook == "tcp_connect" && e.binary == process.binary)`
	ExprConfident    = `route_confidence >= 0.90`
)

// MaxExpressionLength is the most characters an expression may have.
const MaxExpressionLength = 1024

// Expressions is the fake port.ExpressionEngine: it compiles only the
// expressions of its table, each answered by a Go function.
type Expressions struct {
	Table map[string]Expression
}

// NewExpressions returns an Expressions that knows the shipped graph's
// expressions.
func NewExpressions() *Expressions {
	return &Expressions{Table: map[string]Expression{
		ExprEnter: {Answer: func(f decision.Facts) bool {
			return f.Entry.Kind == ledger.KindExec && f.Entry.Process.Container != ""
		}},
		ExprWritablePath: {Answer: func(f decision.Facts) bool {
			return slices.ContainsFunc([]string{"/tmp/", "/dev/shm/", "/var/tmp/"}, func(p string) bool {
				return strings.HasPrefix(f.Entry.Process.Binary, p)
			})
		}},
		ExprCalledOut: {Reads: port.PredicateInputs{Entries: true}, Answer: func(f decision.Facts) bool {
			return slices.ContainsFunc(f.Entries, func(e ledger.Entry) bool {
				return e.Kind == ledger.KindKprobe && e.Hook == "tcp_connect" && e.Process.Binary == f.Entry.Process.Binary
			})
		}},
		ExprConfident: {Answer: func(f decision.Facts) bool { return f.RouteConfidence >= 0.90 }},
	}}
}

// Compile implements port.ExpressionEngine.
func (x *Expressions) Compile(expr string) (port.Predicate, error) {
	if n := utf8.RuneCountInString(expr); n > MaxExpressionLength {
		return nil, fmt.Errorf("the expression is %d characters, more than %d: %w", n, MaxExpressionLength, errs.ErrInvalid)
	}
	fn, ok := x.Table[expr]
	if !ok {
		return nil, fmt.Errorf("expression %q is not in the fake's table: %w", expr, errs.ErrInvalid)
	}
	return fn, nil
}

type Expression struct {
	Answer func(decision.Facts) bool
	Reads  port.PredicateInputs
}

func (p Expression) Inputs() port.PredicateInputs { return p.Reads }

func (p Expression) Eval(ctx context.Context, f decision.Facts) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	return p.Answer(f), nil
}

// The lab recording's container, testdata/recordings/lab-docker-exec.jsonl
// and its .containers.json.
var labContainer = ledger.Container{
	ID:    "79468db89ca1f24eedc282e9a74ba93",
	Name:  "lab-scenario",
	Image: "debian:trixie-slim",
}

// labEntry builds one entry of the lab recording.
func labEntry(f ledger.EntryFields) ledger.Entry {
	e, err := ledger.NewEntry(f)
	if err != nil {
		panic(err) // the values below are fixed and valid
	}
	return e
}

// labProcess is /tmp/.x/kworkerd as the lab recording's lines 46 and 47
// name it.
func labProcess(binary string) ledger.ProcessRef {
	return ledger.ProcessRef{
		ExecID:    "b21ldHN1a2UtbGFiOjYwMDM4OTM0MzI5NjoyMTQ3Ng==",
		Parent:    "b21ldHN1a2UtbGFiOjYwMDM4NjY1MjU5MDoyMTQ2Ng==",
		PID:       21476,
		UID:       0,
		AUID:      new(uint32(4294967295)),
		Binary:    binary,
		Args:      `-c "exec 3<>/dev/tcp/1.1.1.1/443 && echo connected; exec 3>&-"`,
		Cwd:       "/",
		Container: labContainer.ID,
		Started:   time.Date(2026, 11, 25, 12, 27, 57, 309089954, time.UTC),
	}
}

// LabExec is the lab recording's exec of /tmp/.x/kworkerd (line 46).
func LabExec() ledger.Entry {
	return labEntry(ledger.EntryFields{
		At:      time.Date(2026, 11, 25, 12, 27, 57, 309089915, time.UTC),
		Node:    "ometsuke-lab",
		Kind:    ledger.KindExec,
		Process: labProcess("/tmp/.x/kworkerd"),
	})
}

// LabConnect is the lab recording's tcp_connect of /tmp/.x/kworkerd to
// 1.1.1.1:443 (line 47).
func LabConnect() ledger.Entry {
	return labEntry(ledger.EntryFields{
		At:      time.Date(2026, 11, 25, 12, 27, 57, 309581901, time.UTC),
		Node:    "ometsuke-lab",
		Kind:    ledger.KindKprobe,
		Process: labProcess("/tmp/.x/kworkerd"),
		Hook:    "tcp_connect",
		Args:    []string{"tcp 172.17.0.2:32950 -> 1.1.1.1:443"},
		Policy:  "tmp-binary-connect",
		Tags:    []string{"severity:critical", "network"},
		Action:  ledger.ActionPost,
	})
}

// LabFacts are the facts of the lab recording's /tmp/.x/kworkerd exec,
// with the entries that follow it, its tcp_connect among them.
func LabFacts() decision.Facts {
	return decision.Facts{
		Entry:     LabExec(),
		Container: labContainer,
		Entries:   []ledger.Entry{LabExec(), LabConnect()},
	}
}

// LabFactsOf is LabFacts with the exec's program replaced by binary: the
// same exec, had it run, say, /usr/bin/id.
func LabFactsOf(binary string) decision.Facts {
	f := LabFacts()
	f.Entry.Process.Binary = binary
	return f
}
