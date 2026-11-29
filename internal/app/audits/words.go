package audits

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/egeominotti/ometsuke/internal/app/words"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
)

// refusalLimit is how many characters of Tetragon's words a refusal's row
// keeps; the record keeps them all.
const refusalLimit = 200

// The words of a refusal, by the act refused (contract section 5, "Audit").
var refusals = map[string]string{
	audit.RefusedEnforce: "Tetragon refused the switch to enforce",
	audit.RefusedLoad:    "Tetragon refused to load the policy",
	audit.RefusedWatch:   "Tetragon refused the return to watching",
	audit.RefusedReload:  "Tetragon refused to load the policy again",
}

// rowOf is the row of the Audit log screen for r (contract section 5,
// "Audit"). Subjects and reasons are event text or a person's words, and go
// out unchanged: the console prints them through printable().
func rowOf(r audit.Record) Row {
	row := Row{
		ID: r.ID, At: r.At, Verdict: string(r.Verdict), Source: string(r.Source),
		What: string(r.Action), Target: r.Subject, Reason: r.Reason, By: by(r),
	}
	switch r.Action {
	case audit.ActEgressIntent:
		row.What = "Approved workload egress change: " + r.Detail
	case audit.ActEgressResult:
		row.What = "Reconciled workload egress change: " + r.Detail
	case audit.ActAutonomyApprove:
		row.What = "Approved socket rejection for one reviewed executable"
	case audit.ActAutonomyArm:
		row.What = "Delegated socket protection for a directory"
	case audit.ActAutonomyDisarm:
		row.What = "Revoked delegated socket protection"
	case audit.ActAutonomyObserve:
		row.What = "Verified the delegated observation policy"
	case audit.ActAutonomyProve:
		row.What = "Recorded the delegated monitor proof"
	case audit.ActAutonomyAssess:
		row.What = "Recorded a delegated response assessment"
	case audit.ActAutonomyApply:
		row.What = "Verified the delegated enforcement policy"
	case audit.ActAutonomyEffect:
		row.What = "Observed a socket rejection under the delegation"
	case audit.ActAutonomyPause:
		row.What = "Recorded a limit on delegated protection"
	case audit.ActAutonomyRemoved:
		row.What = "Verified delegated policies were removed"
	case audit.ActProtectionArm:
		row.What = "Armed automatic monitoring for policy review"
	case audit.ActProtectionDisarm:
		row.What = "Disarmed the policy review profile"
	case audit.ActProtectionTrigger:
		row.What = "Proposed a policy review after a new withheld intervention"
	case audit.ActProtectionResolved:
		row.What = "Closed the protection review after operator confirmation"
	case audit.ActProtectionPaused:
		row.What = "Paused automatic policy protection"
	case audit.ActConnect:
		row.What = "Connected to Tetragon"
	case audit.ActPolicyLoad:
		row.What = "Loaded a policy in watch mode"
	case audit.ActPolicyEnforce:
		row.What = "Switched a policy to enforce"
	case audit.ActPolicyWatch:
		row.What = "Returned a policy to watching"
	case audit.ActPolicyRefused:
		row.What = refusals[r.Detail]
		if row.What == "" {
			row.What = "Tetragon refused a change to the policy"
		}
		row.Reason = cut(r.Reason, refusalLimit)
	case audit.ActPolicyReload:
		row.What, row.Target = reloaded(r.Subject, r.Detail)
	case audit.ActPolicyReset:
		row.What = "Returned a policy to watching after Tetragon restarted"
		if r.Detail == audit.ResetOnLoad {
			row.What = "Returned a policy to watching as it loaded"
		}
	case audit.ActCaseOpen:
		row.What = "Opened case " + caseID(r.Subject)
		if graph, revision, ok := audit.ParseCaseDetail(r.Detail); ok {
			row.Target = fmt.Sprintf("graph %s, revision %d", graph, revision)
		} else {
			row.Target = r.Detail
		}
	case audit.ActCaseAction:
		row.What = "Executed sealed response action: " + r.Detail
	case audit.ActAgentProposal:
		switch {
		case r.Detail == "policy-draft":
			row.What = "Proposed an unproven policy draft"
		case strings.HasPrefix(r.Detail, "case-recommendation:"):
			verdict := strings.TrimPrefix(r.Detail, "case-recommendation:")
			row.What = "Recommended " + verdict + " on case " + caseID(r.Subject)
		default:
			row.What = "Submitted an agent proposal"
		}
	case audit.ActGraphEdit:
		row.What = "Saved decision graph revision"
		if r.Detail != "" {
			row.Target = r.Subject + " (revision " + r.Detail + ")"
		}
	case audit.ActDFIRDrift:
		row.What = "Detected host DFIR baseline drift"
		if r.Detail != "" {
			row.Target = r.Subject + " (" + r.Detail + ")"
		}
	case audit.ActWatchlistHit:
		row.What = "Matched live IOC watchlist indicator"
		if r.Detail != "" {
			row.Target = r.Subject + " · " + r.Detail
		}
	case audit.ActFleetEnroll:
		row.What = "Enrolled Post-Quantum fleet node"
	case audit.ActFleetRevoke:
		row.What = "Revoked and removed fleet node"
	case audit.ActFleetToken:
		row.What = "Managed fleet enrollment token"
	case audit.ActFleetSSHDeploy:
		row.What = "Launched ephemeral SSH agent deployment"
	case audit.ActFleetRemoteAction:
		row.What = "Executed sealed remote node action: " + r.Detail
	case audit.ActAlertSettings:
		row.What = "Updated alert delivery settings"
	case audit.ActAlertEmailResolve:
		switch r.Detail {
		case "retry":
			row.What = "Queued an email again after checking the relay"
		case "failed":
			row.What = "Closed failed email delivery after checking the relay"
		case "delivered":
			row.What = "Confirmed delivery from the email relay log"
		}
	case audit.ActProviders:
		row.What = "Updated model provider settings"
	case audit.ActCaseSeal:
		row.What = "Approved: " + r.Detail
		if r.Verdict == audit.Rejected {
			row.What = "Rejected: " + r.Detail
		}
	}
	return row
}

// reloaded is the what and target of a reload of count policies, the first
// named first: the singular for one (README, pre-flight P23).
func reloaded(first, count string) (what, target string) {
	n, err := strconv.ParseUint(count, 10, 64)
	switch {
	case err != nil || n == 0:
		return "Loaded policies again after Tetragon restarted", first
	case n == 1:
		return "Loaded 1 policy again after Tetragon restarted", first
	}
	return "Loaded " + words.Count(n) + " policies again after Tetragon restarted",
		first + " and " + words.Count(n-1) + " more"
}

// caseID is a case's ID with four digits, as the console labels cases.
func caseID(id string) string {
	n, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return id
	}
	return fmt.Sprintf("%04d", n)
}

// by says who acted: Ometsuke, or the operator and what they did with
// Ometsuke's draft.
func by(r audit.Record) string {
	if r.Actor.Kind == audit.KindOmetsuke {
		return "Ometsuke"
	}
	if r.Actor.Kind == audit.KindAgent {
		return r.Actor.Name + " (agent)"
	}
	switch r.Source {
	case audit.DraftAccepted:
		return r.Actor.Name + ", accepting Ometsuke's draft"
	case audit.DraftEdited:
		return r.Actor.Name + ", editing Ometsuke's draft"
	}
	return r.Actor.Name
}

// cut is s up to limit characters.
func cut(s string, limit int) string {
	if utf8.RuneCountInString(s) <= limit {
		return s
	}
	return string([]rune(s)[:limit])
}
