package policyschema

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"go.yaml.in/yaml/v4"
)

// AddBinaryAllowlist prepends a fail-closed matchBinaries (In + NoPost) selector for binary to every
// kprobe hook in policyYAML, or appends binary to an existing leading NoPost allowlist selector.
// It validates the resulting YAML against the pinned Tetragon schema before returning.
func AddBinaryAllowlist(policyYAML, binary string) (string, string, error) {
	bin := strings.TrimSpace(binary)
	if bin == "" || !strings.HasPrefix(bin, "/") || strings.ContainsAny(bin, " \t\r\n") {
		return "", "", errs.Invalid("Invalid binary path", "Binary must be an absolute path without whitespace, such as /usr/bin/systemd-journald.")
	}
	var doc map[string]any
	if err := yaml.Unmarshal([]byte(policyYAML), &doc); err != nil {
		return "", "", errs.Invalid("Invalid policy YAML", fmt.Sprintf("Could not parse YAML: %v", err))
	}
	spec, ok := doc["spec"].(map[string]any)
	if !ok {
		return "", "", errs.Invalid("Invalid policy YAML", "Policy has no spec section.")
	}
	kprobes, ok := spec["kprobes"].([]any)
	if !ok || len(kprobes) == 0 {
		return "", "", errs.Invalid("Unsupported policy", "Binary allowlisting currently supports policies with kprobes hooks.")
	}
	updatedHooks := 0
	for i, rawHook := range kprobes {
		hook, ok := rawHook.(map[string]any)
		if !ok {
			continue
		}
		selectors, _ := hook["selectors"].([]any)
		if merged, ok := mergeLeadingAllowlist(selectors, bin); ok {
			hook["selectors"] = merged
			kprobes[i] = hook
			updatedHooks++
			continue
		}
		if len(selectors) >= 5 {
			return "", "", errs.Invalid("Selector limit reached", "Tetragon allows at most 5 selectors per kprobe hook; remove a selector before adding an allowlist.")
		}
		allowSel := map[string]any{
			"matchBinaries": []any{
				map[string]any{
					"operator": "In",
					"values":   []any{bin},
				},
			},
			"matchActions": []any{
				map[string]any{"action": "NoPost"},
			},
		}
		hook["selectors"] = append([]any{allowSel}, selectors...)
		kprobes[i] = hook
		updatedHooks++
	}
	if updatedHooks == 0 {
		return "", "", errs.Invalid("Unsupported policy", "No kprobe hooks were found to update.")
	}
	spec["kprobes"] = kprobes
	out, err := yaml.Marshal(doc)
	if err != nil {
		return "", "", fmt.Errorf("encode allowlist policy: %w", err)
	}
	text := string(out)
	if _, problems := New().Parse(text); len(problems) > 0 {
		return "", "", errs.Invalid("Schema validation failed", problems[0].Message)
	}
	note := fmt.Sprintf("Prepended fail-closed matchBinaries In + NoPost allowlist for %s across %d kprobe hook(s). Unknown binaries remain covered.", bin, updatedHooks)
	return text, note, nil
}

func mergeLeadingAllowlist(selectors []any, bin string) ([]any, bool) {
	if len(selectors) == 0 {
		return nil, false
	}
	first, ok := selectors[0].(map[string]any)
	if !ok || len(first) != 2 {
		return nil, false
	}
	actions, ok := first["matchActions"].([]any)
	if !ok || len(actions) != 1 {
		return nil, false
	}
	act, ok := actions[0].(map[string]any)
	if !ok || act["action"] != "NoPost" {
		return nil, false
	}
	bins, ok := first["matchBinaries"].([]any)
	if !ok || len(bins) != 1 {
		return nil, false
	}
	entry, ok := bins[0].(map[string]any)
	if !ok || len(entry) != 2 || entry["operator"] != "In" {
		return nil, false
	}
	if fc, _ := entry["followChildren"].(bool); fc {
		return nil, false
	}
	rawVals, _ := entry["values"].([]any)
	vals := make([]string, 0, len(rawVals)+1)
	for _, v := range rawVals {
		if s, ok := v.(string); ok {
			vals = append(vals, s)
		}
	}
	if !slices.Contains(vals, bin) {
		vals = append(vals, bin)
	}
	anyVals := make([]any, len(vals))
	for i, v := range vals {
		anyVals[i] = v
	}
	entry["values"] = anyVals
	bins[0] = entry
	first["matchBinaries"] = bins
	selectors[0] = first
	return selectors, true
}
