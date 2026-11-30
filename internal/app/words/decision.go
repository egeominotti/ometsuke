package words

import (
	"strings"

	"github.com/egeominotti/ometsuke/internal/domain/decision"
)

// ProposalHop describes the action proposed at the end of a route.
func ProposalHop(proposal string) string {
	switch proposal {
	case decision.ProposeIsolate:
		return "isolate the container"
	case decision.ProposeFreeze:
		return "freeze the process"
	case decision.ProposeKill:
		return "kill the process"
	default:
		return "keep observing"
	}
}

// JudgeLabel displays the name and exact pinned version without repeating the prefix.
func JudgeLabel(pin decision.JudgePin) string {
	return strings.TrimSpace(pin.Name + " " + strings.TrimPrefix(pin.Version, pin.Name+"-"))
}

func StepKind(k decision.Kind, judge string, graph bool) string {
	switch k {
	case decision.KindRead:
		return "Read from the event"
	case decision.KindCheck:
		return "Checked by code"
	case decision.KindJudged:
		return "Judged by " + judge
	case decision.KindInvestigated:
		return "Investigated by AI"
	default:
		if graph {
			return "Action, needs a seal"
		}
		return "Proposed action"
	}
}
