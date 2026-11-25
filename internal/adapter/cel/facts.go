package cel

import (
	"slices"

	celgo "cel.dev/cel-go/cel"

	"github.com/egeominotti/ometsuke/internal/domain/decision"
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
		celgo.Variable(varEntries, celgo.ListType(record)),
		celgo.Variable(varRouteConfidence, celgo.DoubleType),
	}
}

// activation binds f to the variables. Every value is a copy: nothing an
// expression is given aliases the facts.
func activation(f decision.Facts) map[string]any {
	e, p := f.Entry, f.Entry.Process
	entries := make([]map[string]any, len(f.Entries))
	for i, x := range f.Entries {
		entries[i] = map[string]any{
			"kind":         string(x.Kind),
			"hook":         x.Hook,
			"args":         texts(x.Args),
			"policy":       x.Policy,
			"action":       string(x.Action),
			"binary":       x.Process.Binary,
			"process_args": x.Process.Args,
			"pid":          int64(x.Process.PID),
		}
	}
	return map[string]any{
		varEvent: map[string]any{
			"kind":     string(e.Kind),
			"hook":     e.Hook,
			"args":     texts(e.Args),
			"policy":   e.Policy,
			"tags":     texts(e.Tags),
			"action":   string(e.Action),
			"severity": e.Severity.String(),
		},
		varProcess: map[string]any{
			"binary":       p.Binary,
			"args":         p.Args,
			"cwd":          p.Cwd,
			"pid":          int64(p.PID),
			"uid":          int64(p.UID),
			"in_init_tree": p.InInitTree,
			"container_id": string(p.Container),
		},
		varContainer: map[string]any{
			"id":    string(f.Container.ID),
			"name":  f.Container.Name,
			"image": f.Container.Image,
		},
		varEntries:         entries,
		varRouteConfidence: f.RouteConfidence,
	}
}

// texts is a copy of s, empty rather than nil.
func texts(s []string) []string {
	if s == nil {
		return []string{}
	}
	return slices.Clone(s)
}
