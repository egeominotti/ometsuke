package assist

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
)

// AutonomousAssessment has no authority to select a host, path or kernel action.
type AutonomousAssessment struct {
	Approved           bool
	Model, Disposition string
}

// AssessAutonomous is called only after the controller has independently
// verified all four prerequisites. No host-derived string leaves the process.
func AssessAutonomous(ctx context.Context, reader Reader) (AutonomousAssessment, error) {
	brief := port.Brief{
		Operation: "autonomous_assessment",
		ValidateAnswer: func(claims []casework.Claim) error {
			if assessmentDisposition(claims) == "invalid" {
				return port.ErrInvalidResponse
			}
			return nil
		},
		Proposal: "Evaluate whether the operator's delegated socket rule matches the verified observations.",
		Evidence: 4,
		Document: "[1] The operator explicitly designated a directory in which programs must not initiate socket connections.\n" +
			"[2] The host recorded a new execution inside that directory and a later TCP connect observation for the same execution.\n" +
			"[3] The exact executable's socket response was schema-checked and all its hooks were verified in monitor mode.\n" +
			"[4] After attachment the kernel reported a new withheld socket override for that exact executable.",
	}
	const question = "Classify this evidence against the recorded directory rule. Does it prove a match: an in-scope execution contacted a TCP hook and its exact verified monitor later withheld a socket override? If all conditions are documented, return one claim with text MATCH and refs [1,2,3,4]. If any condition is missing or inconsistent, return one claim with text INSUFFICIENT and cite its basis. Classify the evidence, without drawing a conclusion about malicious intent."
	answer, err := reader.AnswerBrief(ctx, brief, question)
	if err != nil {
		if errors.Is(err, port.ErrInvalidResponse) {
			return AutonomousAssessment{Disposition: "invalid"}, err
		}
		return AutonomousAssessment{}, err
	}
	disposition := assessmentDisposition(answer.Claims)
	return AutonomousAssessment{Approved: disposition == "apply", Model: answer.Model, Disposition: disposition}, nil
}

func assessmentDisposition(claims []casework.Claim) string {
	if len(claims) != 1 || len(claims[0].Refs) == 0 {
		return "invalid"
	}
	switch strings.TrimSpace(claims[0].Text) {
	case "INSUFFICIENT":
		return "observe"
	case "MATCH":
		refs := claims[0].Refs
		if len(refs) == 4 && slices.Contains(refs, 1) && slices.Contains(refs, 2) && slices.Contains(refs, 3) && slices.Contains(refs, 4) {
			return "apply"
		}
	}
	return "invalid"
}
