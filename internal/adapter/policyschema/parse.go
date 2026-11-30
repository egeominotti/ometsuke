package policyschema

import (
	"slices"
	"strconv"
	"strings"

	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

func object(v any) map[string]any { m, _ := v.(map[string]any); return m }
func array(v any) []any           { a, _ := v.([]any); return a }
func word(v any) string           { s, _ := v.(string); return s }

func describe(doc map[string]any, text string) (policy.Spec, []policy.Problem) {
	meta := object(doc["metadata"])
	spec := object(doc["spec"])
	p := policy.Spec{
		Name: word(meta["name"]), Description: word(object(meta["annotations"])["ometsuke.io/description"]),
		Text: text, Lines: strings.Count(strings.TrimSuffix(text, "\n"), "\n") + 1,
	}
	for _, item := range array(spec["options"]) {
		option := object(item)
		if word(option["name"]) == "policy-mode" && word(option["value"]) == "enforce" {
			p.DeclaredMode = policy.Enforce
		}
	}
	var ps []policy.Problem
	if !policy.ValidName(p.Name) {
		ps = append(ps, policy.Problem{Path: "/metadata/name", Message: "Use a lowercase policy name of 1 to 63 characters, starting and ending with a letter or digit."})
	}
	for _, key := range []string{"podSelector", "containerSelector"} {
		if _, ok := spec[key]; ok {
			ps = append(ps, policy.Problem{Path: "/spec/" + key, Message: "These selectors need Kubernetes."})
		}
	}
	macros := object(spec["selectorsMacros"])
	seenMacros := make(map[string]bool)
	var expandMacro func(name string)
	expandMacro = func(name string) {
		if name == "" || seenMacros[name] {
			return
		}
		seenMacros[name] = true
		m := object(macros[name])
		if m == nil {
			return
		}
		readSelector(m, "/spec/selectorsMacros/"+name, &p, &ps)
		for _, nested := range array(m["macros"]) {
			expandMacro(word(nested))
		}
	}
	sections := 0
	for _, section := range []string{"kprobes", "fentries", "tracepoints", "lsmhooks", "uprobes", "usdts"} {
		hooks := array(spec[section])
		if len(hooks) == 0 {
			continue
		}
		sections++
		for i, item := range hooks {
			hook := object(item)
			for _, call := range calls(section, hook) {
				p.Hooks = append(p.Hooks, policy.HookDecl{Section: section, Call: call})
			}
			for j, selector := range array(hook["selectors"]) {
				path := "/spec/" + section + "/" + strconv.Itoa(i) + "/selectors/" + strconv.Itoa(j)
				sel := object(selector)
				readSelector(sel, path, &p, &ps)
				for _, entry := range array(sel["macros"]) {
					expandMacro(word(entry))
				}
			}
		}
	}
	if sections > 1 {
		ps = append(ps, policy.Problem{Path: "/spec", Message: "Use one kind of hook per policy."})
	}
	return p, ps
}

func readSelector(s map[string]any, path string, p *policy.Spec, ps *[]policy.Problem) {
	if _, ok := s["matchWorkloads"]; ok {
		*ps = append(*ps, policy.Problem{Path: path + "/matchWorkloads", Message: "These selectors need Kubernetes."})
	}
	for _, field := range []string{"matchActions", "matchReturnActions"} {
		for _, item := range array(s[field]) {
			a := word(object(item)["action"])
			if a != "" && !slices.Contains(p.Actions, a) {
				p.Actions = append(p.Actions, a)
			}
		}
	}
}

func calls(section string, h map[string]any) []string {
	switch section {
	case "lsmhooks":
		return []string{word(h["hook"])}
	case "tracepoints":
		return []string{word(h["subsystem"]) + "/" + word(h["event"])}
	case "usdts":
		return []string{word(h["path"]) + ":" + word(h["provider"]) + ":" + word(h["name"])}
	case "uprobes":
		path := word(h["path"])
		var out []string
		for _, sym := range array(h["symbols"]) {
			out = append(out, path+":"+word(sym))
		}
		if len(out) == 0 {
			return []string{path}
		}
		return out
	default:
		return []string{word(h["call"])}
	}
}
