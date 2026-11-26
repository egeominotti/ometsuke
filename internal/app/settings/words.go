package settings

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/egeominotti/ometsuke/internal/app/decide"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

const linksNote = "A judge puts a number on a question the graph asks; thresholds are tuned per judge and version, so replay recorded events before switching. The language model explains what happened in plain words and answers your questions. Neither can act: every action needs a seal. Entries sent to either are redacted first, but patterns cannot catch every secret, so keep secrets out of arguments."

func tetragon(f Facts, c health.Connection) Link {
	address := c.Socket
	if address == "" {
		address = f.Socket
	}
	if address == "" {
		address = "not set"
	}
	l := Link{Name: "Tetragon", Role: "events and policies", Address: address, State: "not connected", Tone: "danger"}
	switch {
	case c.State == health.ConnReplay || f.Replaying:
		l.State, l.Tone = "replaying a recording", "info"
	case c.State == health.ConnConnected:
		l.State, l.Tone = "connected", "success"
	case c.State == health.ConnReconnecting || c.State == health.ConnConnecting:
		l.State, l.Tone = "reconnecting", "warning"
	}
	return l
}

func docker(f Facts) Link {
	l := Link{Name: "Docker", Role: "container names and images", Address: "off", State: "off", Tone: "muted"}
	if f.Docker == "" || f.Docker == "off" || f.Replaying {
		return l
	}
	l.Address = f.Docker
	if f.DockerAvailable {
		l.State, l.Tone = "in use", "success"
	} else {
		l.State, l.Tone = "not found", "warning"
		l.Address += "  not found at start; start Ometsuke again once Docker runs"
	}
	return l
}

func judge(name, id, url, from, key, active string, graphs []decide.GraphState) Link {
	l := Link{Name: name, Role: "a judge", Address: "set " + key + " to use it", State: "not configured", Tone: "muted"}
	if from == "" {
		return l
	}
	var versions []string
	for _, g := range graphs {
		pin := g.Graph.Judge()
		if pin.Name == id && pin.Version != "" {
			versions = append(versions, pin.Version)
		}
	}
	slices.Sort(versions)
	versions = slices.Compact(versions)
	pins := "model: none pinned"
	if len(versions) > 0 {
		pins = "model " + strings.Join(versions, ", ")
	}
	l.Address = url + "  " + pins + ", key from " + from
	l.Role, l.State = "a second judge, ready to compare", "not in use"
	if active == id {
		l.Role, l.State, l.Tone = "the judge in use: a probability per question", "in use", "success"
	}
	return l
}

func model(f Facts) Link {
	l := Link{Name: "Language model", Role: "explains and answers you", Address: "set a language model in the startup configuration", State: "not configured", Tone: "muted"}
	if f.ModelProvider == "" {
		return l
	}
	l.Address = fmt.Sprintf("%s  %s, model %s, format %s", f.ModelURL, f.ModelProvider, f.Model, f.ModelFormat)
	if !f.ModelEnabled {
		l.Address += ", key not set"
		return l
	}

	l.State, l.Tone = "in use", "success"
	if f.ModelKeyFrom == "" {
		l.Address += ", no key (local endpoint)"
	} else {
		l.Address += ", key from " + f.ModelKeyFrom
	}
	return l
}

func agents(f Facts) Link {
	l := Link{Name: "Agents (MCP)", Role: "read-only tools for AI agents", Address: "http://" + f.Listen + "/mcp", State: "off", Tone: "muted"}
	if f.MCP {
		l.State, l.Tone = "on", "success"
	}
	return l
}

var cutPoint = regexp.MustCompile(`\broute_confidence\s*>=\s*([0-9.]+)`)

func judgment(graphs []decide.GraphState, whenOut string) Judgment {
	j := Judgment{Low: "none", High: "none", Cut: "none", Note: "No graph is loaded.",
		WhenOut: []BudgetChoice{
			{"Stop judging and bring uncertain events to a person", whenOut != "record"},
			{"Stop judging and only record", whenOut == "record"},
		},
		WhenOutNote: "A flood of events cannot spend more than this. The kernel policies keep working either way.",
	}
	if len(graphs) == 0 {
		return j
	}
	g := graphs[0].Graph
	for _, step := range g.Steps() {
		if step.Kind == decision.KindJudged && j.Low == "none" {
			j.Low, j.High = fmt.Sprintf("%.2f", step.Thresholds.No), fmt.Sprintf("%.2f", step.Thresholds.Yes)
		}
		if step.Kind == decision.KindCheck && j.Cut == "none" {
			if parts := cutPoint.FindStringSubmatch(step.Expr); len(parts) > 0 {
				if n, err := strconv.ParseFloat(parts[1], 64); err == nil && n >= 0 && n <= 1 {
					j.Cut = fmt.Sprintf("%.2f", n)
				}
			}
		}
	}
	pin := g.Judge()
	j.Note = fmt.Sprintf("These are the values of graph %s, revision %d", g.Name(), g.Revision())
	if pin.Name != "" {
		j.Note += ", set for " + pin.Name + " " + strings.TrimPrefix(pin.Version, pin.Name+"-")
	}
	j.Note += ". They have not been tuned on this host's events: replay before trusting them."
	return j
}

func access(f Facts) Access {
	configured := "flags, the environment"
	if f.ConfigFile != "" {
		configured += ", " + f.ConfigFile
	}
	return Access{
		Rows: []AccessRow{
			{Label: "Listening on", Value: f.Listen, Mono: true},
			{Label: "Reach from elsewhere", Value: "Off. Turning it on requires sign-in first."},
			{Label: "Actions that need a seal", Value: "Load a policy, switch to enforce, return to watching, seal a case"},
			{Label: "Sealing as", Value: f.Operator},
			{Label: "Ledger kept for", Value: "As long as the data directory is kept"},
			{Label: "Audit log kept for", Value: "Always"},
			{Label: "Policies after a restart", Value: "Loaded again from Ometsuke's copies, in watch mode"},
			{Label: "Configured by", Value: configured},
		},
		Redact: Redact{
			Checked: true,
			Label:   "Redact secrets in arguments before anything leaves this host",
			Note:    "Patterns for tokens, passwords and keys are replaced before an entry is sent for judgment or explanation. This cannot be turned off.",
		},
	}
}
