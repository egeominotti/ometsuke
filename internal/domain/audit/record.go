package audit

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// Action is what a record says was done. Each says what its Subject and
// Detail hold; the words of a row are built from them (contract section 5,
// "Audit").
type Action string

const (
	ActEgressIntent       Action = "egress-intent"
	ActEgressResult       Action = "egress-result"
	ActAutonomyApprove    Action = "autonomy-approve"
	ActAutonomyArm        Action = "autonomy-arm"
	ActAutonomyDisarm     Action = "autonomy-disarm"
	ActAutonomyObserve    Action = "autonomy-observe"
	ActAutonomyProve      Action = "autonomy-prove"
	ActAutonomyAssess     Action = "autonomy-assess"
	ActAutonomyApply      Action = "autonomy-apply"
	ActAutonomyEffect     Action = "autonomy-effect"
	ActAutonomyPause      Action = "autonomy-pause"
	ActAutonomyRemoved    Action = "autonomy-removed"
	ActProtectionArm      Action = "protection-arm"
	ActProtectionDisarm   Action = "protection-disarm"
	ActProtectionTrigger  Action = "protection-trigger"
	ActProtectionPaused   Action = "protection-paused"
	ActProtectionResolved Action = "protection-resolved"
)

// The actions.
const (
	ActAlertSettings     Action = "alert-settings"
	ActAlertEmailResolve Action = "alert-email-resolve"
	ActProviders         Action = "provider-settings"
	// ActConnect: Ometsuke connected to Tetragon, asked for by the operator
	// (README, decision 2). Subject: the socket.
	ActConnect Action = "connect"
	// ActPolicyLoad: a sealed load in watch mode. Subject: the policy.
	ActPolicyLoad Action = "policy-load"
	// ActPolicyEnforce: a sealed switch to enforce. Subject: the policy.
	ActPolicyEnforce Action = "policy-enforce"
	// ActPolicyWatch: a sealed return to watching. Subject: the policy.
	ActPolicyWatch Action = "policy-watch"
	// ActPolicyRefused: Tetragon refused an act on a policy. Subject: the
	// policy; Detail: the act refused, one of the Refused constants; Reason:
	// Tetragon's words.
	ActPolicyRefused Action = "policy-refused"
	// ActPolicyReload: kept copies were loaded again in watch mode after
	// Tetragon restarted. Subject: the first policy; Detail: how many, in
	// decimal digits.
	ActPolicyReload Action = "policy-reload"
	// ActPolicyReset: Ometsuke returned a policy to watching. Subject: the
	// policy; Detail: ResetOnLoad when it came up enforcing as it loaded,
	// else (ResetOnRestart) after Tetragon restarted.
	ActPolicyReset Action = "policy-reset"
	// ActCaseOpen: a graph opened a case. Subject: the case's ID, in decimal
	// digits; Detail: CaseDetail of its graph and revision.
	ActCaseOpen Action = "case-open"
	// ActCaseSeal: a person sealed a case. Subject: what the proposal acts
	// on, as the case names it; Detail: the proposal's words, such as
	// "Isolate payments-db".
	ActCaseSeal Action = "case-seal"
	// ActCaseAction: a person executed a sealed response action (E-7).
	ActCaseAction Action = "case-action"
	// ActAgentProposal: an MCP agent submitted a non-enforcing policy draft or
	// case recommendation (A-4/A-5). It never alters kernel state and never seals.
	ActAgentProposal Action = "agent-proposal"
	// ActGraphEdit: an operator sealed and saved a decision graph revision (J-9).
	ActGraphEdit Action = "graph-edit"
	// ActDFIRDrift: scheduled host DFIR baseline sweep detected forensic drift.
	ActDFIRDrift Action = "dfir-drift"
	// ActWatchlistHit: a live ledger entry matched an operator IOC watchlist indicator.
	ActWatchlistHit Action = "watchlist-hit"
	// ActFleetEnroll: a remote Linux node completed Post-Quantum enrollment.
	ActFleetEnroll Action = "fleet-enroll"
	// ActFleetRevoke: an administrator revoked and removed a fleet node.
	ActFleetRevoke Action = "fleet-revoke"
	// ActFleetToken: an administrator created or revoked a fleet enrollment token.
	ActFleetToken Action = "fleet-token"
	// ActFleetSSHDeploy: an administrator launched an ephemeral remote SSH agent install.
	ActFleetSSHDeploy Action = "fleet-ssh-deploy"
	// ActFleetRemoteAction: an operator executed a sealed action on an opt-in remote node.
	ActFleetRemoteAction Action = "fleet-remote-action"
	// ActFleetRollout: an operator staged a monitor-only policy canary rollout across a cluster.
	ActFleetRollout Action = "fleet-rollout"
	// ActFourEyesRequest: first operator requested a Four-Eyes cryptographic seal approval.
	ActFourEyesRequest Action = "four-eyes-request"
	// ActFourEyesCosign: second distinct operator cosigned a Four-Eyes approval seal.
	ActFourEyesCosign Action = "four-eyes-cosign"
	// ActFourEyesReject: second operator rejected a pending Four-Eyes approval request.
	ActFourEyesReject Action = "four-eyes-reject"
	// ActFourEyesConsume: a sealed Four-Eyes approval was atomically consumed for a guarded enforcement/action.
	ActFourEyesConsume Action = "four-eyes-consume"
	// ActWORMPush: a signed WORM audit archive was uploaded to S3 Object Lock storage.
	ActWORMPush Action = "worm-push"
	// ActDeadManRollback: a fleet agent automatically reverted an enforced policy to monitor mode after hub heartbeat loss.
	ActDeadManRollback Action = "policy-deadman-rollback"
)

// The acts a policy-refused record names in its Detail.
const (
	RefusedLoad    = "load"
	RefusedEnforce = "enforce"
	RefusedWatch   = "watch"
	RefusedReload  = "reload"
)

// The occasions a policy-reset record names in its Detail.
const (
	ResetOnRestart = "restart"
	ResetOnLoad    = "load"
)

// Record is one entry of the audit log. A use case never builds one field
// by field: it calls Sealed or ByOmetsuke.
type Record struct {
	ID       int64 // set by the log
	At       time.Time
	Actor    Actor
	Verdict  Verdict
	Action   Action
	Subject  string // a policy's name, a case's ID, a socket
	Detail   string // what the words need besides: a count, a graph and revision, a proposal
	Reason   string
	Source   ReasonSource
	PrevHash string // cryptographic link to previous audit row (migration 0025+)
	RowHash  string // SHA-256 digest over prev_hash and record fields
}

// Sealed is the record of an act a person sealed: the seal's actor, time,
// verdict, reason and source.
func Sealed(s Seal, a Action, subject, detail string) Record {
	return Record{
		At: s.At, Actor: s.By, Verdict: s.Verdict, Action: a,
		Subject: subject, Detail: detail, Reason: s.Reason, Source: s.Source,
	}
}

// ByOmetsuke is the record of an act Ometsuke did by itself; its verdict
// and its reason's source are machine.
func ByOmetsuke(at time.Time, a Action, subject, detail, reason string) Record {
	return Record{
		At: at, Actor: Ometsuke(), Verdict: Machine, Action: a,
		Subject: subject, Detail: detail, Reason: reason, Source: FromMachine,
	}
}

// ByAgent is the record of a non-enforcing proposal submitted by an MCP agent.
// An agent can never produce an Approved or Rejected seal.
func ByAgent(at time.Time, agentName string, a Action, subject, detail, reason string) Record {
	return Record{
		At: at, Actor: Agent(strings.TrimSpace(agentName)), Verdict: Machine, Action: a,
		Subject: subject, Detail: detail, Reason: strings.TrimSpace(reason), Source: FromAgent,
	}
}

// Check verifies the actor, verdict and reason provenance for this action
// before either store appends the record.
func (r Record) Check() error {
	if !r.Action.accepts(r.Verdict) {
		return fmt.Errorf("%w: cannot record %q with verdict %q", errs.ErrInvalid, r.Action, r.Verdict)
	}
	if r.Action == ActProviders || r.Action == ActAlertSettings || r.Action == ActAlertEmailResolve {
		if r.Actor.Kind != KindOperator || strings.TrimSpace(r.Actor.Name) == "" || r.Source != FromSettings || r.Reason == "" {
			return fmt.Errorf("%w: settings changes require an attributed operator request", errs.ErrInvalid)
		}
		return checkTime(r.At)
	}
	if r.Action == ActAgentProposal {
		if r.Actor.Kind != KindAgent || strings.TrimSpace(r.Actor.Name) == "" || r.Source != FromAgent || strings.TrimSpace(r.Reason) == "" {
			return fmt.Errorf("%w: an agent proposal requires an attributed agent and reason", errs.ErrInvalid)
		}
		if utf8.RuneCountInString(r.Reason) > MaxReason {
			return fmt.Errorf("%w: agent proposal reason exceeds %d characters", errs.ErrInvalid, MaxReason)
		}
		return checkTime(r.At)
	}
	if r.Verdict == Machine {
		if r.Actor != Ometsuke() || r.Source != FromMachine {
			return fmt.Errorf("%w: a machine act must be attributed to Ometsuke", errs.ErrInvalid)
		}
		return checkTime(r.At)
	}

	s := Seal{By: r.Actor, At: r.At, Verdict: r.Verdict, Reason: r.Reason, Source: r.Source}
	if err := s.Check(); err != nil {
		return fmt.Errorf("%w: invalid audit seal: %v", errs.ErrInvalid, err)
	}
	return nil
}

func (a Action) accepts(v Verdict) bool {
	switch a {
	case ActEgressIntent, ActPolicyLoad, ActPolicyEnforce, ActPolicyWatch, ActProviders, ActAlertSettings, ActAlertEmailResolve, ActProtectionArm, ActProtectionDisarm, ActAutonomyArm, ActAutonomyDisarm, ActAutonomyApprove, ActCaseAction, ActGraphEdit, ActFleetRevoke, ActFleetToken, ActFleetSSHDeploy, ActFleetRemoteAction, ActFleetRollout, ActFourEyesRequest, ActFourEyesCosign, ActFourEyesConsume:
		return v == Approved
	case ActCaseSeal, ActFourEyesReject:
		return v == Approved || v == Rejected
	case ActEgressResult, ActConnect, ActPolicyRefused, ActPolicyReload, ActPolicyReset, ActCaseOpen, ActProtectionTrigger, ActProtectionPaused, ActProtectionResolved,
		ActAutonomyObserve, ActAutonomyProve, ActAutonomyAssess, ActAutonomyApply, ActAutonomyEffect, ActAutonomyPause, ActAutonomyRemoved, ActAgentProposal, ActDFIRDrift, ActWatchlistHit, ActFleetEnroll, ActWORMPush, ActDeadManRollback:
		return v == Machine
	}
	return false
}

// CaseDetail is the Detail of a case-open record: the graph and its
// revision.
func CaseDetail(graph string, revision int) string {
	return graph + "@" + strconv.Itoa(revision)
}

// ParseCaseDetail reads what CaseDetail wrote; ok is false for anything
// else.
func ParseCaseDetail(d string) (graph string, revision int, ok bool) {
	i := strings.LastIndexByte(d, '@')
	if i <= 0 {
		return "", 0, false
	}
	r, err := strconv.Atoi(d[i+1:])
	if err != nil || r < 0 || d[i+1] == '+' || d[i+1] == '-' {
		return "", 0, false
	}
	return d[:i], r, true
}

// ProviderChange records the operator request without copying configuration values.
func ProviderChange(at time.Time, operator, groups string) Record {
	return Record{At: at, Actor: Operator(operator), Verdict: Approved, Action: ActProviders, Subject: groups, Reason: "Saved from Model providers.", Source: FromSettings}
}

// AlertSettingsChange records delivery state while keeping the destination private.
func AlertSettingsChange(at time.Time, operator, channel string, enabled bool) Record {
	state := "disabled"
	if enabled {
		state = "enabled"
	}
	return Record{At: at, Actor: Operator(operator), Verdict: Approved, Action: ActAlertSettings,
		Subject: channel + " delivery", Reason: "Saved from Alert. Delivery is " + state + ".", Source: FromSettings}
}

func AlertEmailResolution(at time.Time, operator, id, resolution string, attempts int) Record {
	finding := "Relay confirmed acceptance"
	if resolution == "retry" || resolution == "failed" {
		finding = "Relay confirmed non-acceptance"
	}
	return Record{At: at, Actor: Operator(operator), Verdict: Approved, Action: ActAlertEmailResolve,
		Subject: id, Detail: resolution, Reason: fmt.Sprintf("%s for email attempt %d.", finding, attempts), Source: FromSettings}
}
