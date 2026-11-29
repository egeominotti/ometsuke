package cel

import (
	"fmt"

	celgo "cel.dev/cel-go/cel"

	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// The variables an expression sees. Each record is a map of string to dyn,
// so that a key a record lacks is an error at evaluation, not at compile;
// route_confidence is a double.
//
//	event       kind, hook, args (list of string), policy, tags (list of
//	            string), action, severity
//	process     binary, args, cwd, pid, uid, in_init_tree, container_id
//	container   id, name, image
//	entries     a list of {kind, hook, args, policy, action, binary,
//	            process_args, pid}
//	route_confidence
const (
	varEvent           = "event"
	varProcess         = "process"
	varContainer       = "container"
	varImage           = "image"
	varEntries         = "entries"
	varRouteConfidence = "route_confidence"
)

// declarations declares the variables to the environment.
func declarations() []celgo.EnvOption {
	record := celgo.MapType(celgo.StringType, celgo.DynType)
	return []celgo.EnvOption{
		celgo.Variable(varEvent, record),
		celgo.Variable(varProcess, record),
		celgo.Variable(varContainer, record),
		celgo.Variable(varImage, record),
		celgo.Variable(varEntries, celgo.ListType(record)),
		celgo.Variable(varRouteConfidence, celgo.DoubleType),
	}
}

// The bounds of the facts an expression is given. Event text is
// attacker-controlled: these keep the copy made for every evaluation, and
// what a single uninterruptible function (a `matches`, a `+`) can be given,
// small. A fact over a bound is an error, never cut: a cut text could
// answer differently from the whole one.
const (
	// MaxFactBytes is the longest text one fact may hold: a path, an
	// argument, a command line. Tetragon's arguments, paths and names are
	// far shorter.
	MaxFactBytes = 64 << 10
	// MaxListItems is the most items of a list of text (args, tags).
	MaxListItems = 256
	// MaxEntries is the most related entries; a judged step's evidence
	// already holds at most 40.
	MaxEntries = 128
	// MaxTotalBytes is the most text all the facts may hold together.
	MaxTotalBytes = 1 << 20
)

// binder copies facts and records the first bound one exceeds.
type binder struct {
	total int
	err   error
}

func (b *binder) fail(format string, args ...any) {
	if b.err == nil {
		b.err = fmt.Errorf(format+": %w", append(args, errs.ErrInvalid)...)
	}
}

// text checks s, the fact named name.
func (b *binder) text(name, s string) string {
	b.total += len(s)
	switch {
	case len(s) > MaxFactBytes:
		b.fail("the fact %s is %d bytes, more than %d", name, len(s), MaxFactBytes)
	case b.total > MaxTotalBytes:
		b.fail("the facts hold more than %d bytes together, at %s", MaxTotalBytes, name)
	}
	return s
}

// texts is a checked copy of s, empty rather than nil.
func (b *binder) texts(name string, s []string) []string {
	if len(s) > MaxListItems {
		b.fail("the fact %s has %d items, more than %d", name, len(s), MaxListItems)
		return []string{}
	}
	out := make([]string, len(s))
	for i, x := range s {
		out[i] = b.text(name, x)
	}
	return out
}

func (b *binder) entryText(idx int, key, s string) string {
	b.total += len(s)
	switch {
	case len(s) > MaxFactBytes:
		b.fail("the fact entries[%d].%s is %d bytes, more than %d", idx, key, len(s), MaxFactBytes)
	case b.total > MaxTotalBytes:
		b.fail("the facts hold more than %d bytes together, at entries[%d].%s", MaxTotalBytes, idx, key)
	}
	return s
}

func (b *binder) entryTexts(idx int, key string, s []string) []string {
	if len(s) > MaxListItems {
		b.fail("the fact entries[%d].%s has %d items, more than %d", idx, key, len(s), MaxListItems)
		return []string{}
	}
	out := make([]string, len(s))
	for i, x := range s {
		out[i] = b.entryText(idx, key, x)
	}
	return out
}

// activation binds f to the variables, or says which bound a fact
// exceeds. Every value is a copy: nothing an expression is given aliases
// the facts.
func activation(f decision.Facts) (map[string]any, error) {
	if len(f.Entries) > MaxEntries {
		return nil, fmt.Errorf("the facts have %d entries, more than %d: %w", len(f.Entries), MaxEntries, errs.ErrInvalid)
	}
	var b binder
	e, p := f.Entry, f.Entry.Process
	entries := make([]map[string]any, len(f.Entries))
	for i, x := range f.Entries {
		entries[i] = map[string]any{
			"kind":         string(x.Kind),
			"hook":         b.entryText(i, "hook", x.Hook),
			"args":         b.entryTexts(i, "args", x.Args),
			"policy":       b.entryText(i, "policy", x.Policy),
			"action":       string(x.Action),
			"binary":       b.entryText(i, "binary", x.Process.Binary),
			"process_args": b.entryText(i, "process_args", x.Process.Args),
			"pid":          int64(x.Process.PID),
		}
	}
	a := map[string]any{
		varEvent: map[string]any{
			"kind":     string(e.Kind),
			"hook":     b.text("event.hook", e.Hook),
			"args":     b.texts("event.args", e.Args),
			"policy":   b.text("event.policy", e.Policy),
			"tags":     b.texts("event.tags", e.Tags),
			"action":   string(e.Action),
			"severity": e.Severity.String(),
		},
		varProcess: map[string]any{
			"binary":       b.text("process.binary", p.Binary),
			"args":         b.text("process.args", p.Args),
			"cwd":          b.text("process.cwd", p.Cwd),
			"pid":          int64(p.PID),
			"uid":          int64(p.UID),
			"in_init_tree": p.InInitTree,
			"container_id": b.text("process.container_id", string(p.Container)),
		},
		varContainer: map[string]any{
			"id":            b.text("container.id", string(f.Container.ID)),
			"name":          b.text("container.name", f.Container.Name),
			"image":         b.text("container.image", f.Container.Image),
			"changes_known": f.ImageChangesKnown,
			"added_files":   b.texts("container.added_files", f.ImageAddedFiles),
		},
		varImage: map[string]any{
			"name":          b.text("image.name", f.Container.Image),
			"changes_known": f.ImageChangesKnown,
			"added_files":   b.texts("image.added_files", f.ImageAddedFiles),
		},
		varEntries:         entries,
		varRouteConfidence: f.RouteConfidence,
	}
	if b.err != nil {
		return nil, b.err
	}
	return a, nil
}
