package httpapi

import (
	"context"
	"strconv"
	"strings"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/egresscontrol"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func optionalValue[T any](v *T) (out T) {
	if v != nil {
		return *v
	}
	return out
}

func (s *server) GetEgress(ctx context.Context, r apitypes.GetEgressRequestObject) (apitypes.GetEgressResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids reading local hub egress controls"); err != nil {
		return nil, err
	}
	if s.egress == nil {
		return nil, notBuilt()
	}
	p := r.Params
	if p.Generation != nil && (p.Target == nil || *p.Target == "") {
		return nil, errs.Invalid(invalidTitle, "A workload generation needs a target key.")
	}
	v, err := s.egress.ViewGeneration(ctx, optionalValue(p.Target), optionalValue(p.Generation), optionalValue(p.From), optionalValue(p.Until))
	if err != nil {
		return nil, err
	}
	return apitypes.GetEgress200JSONResponse{EgressStateJSONResponse: egressWire(v, s.egressSource)}, nil
}

func (s *server) ChangeEgress(ctx context.Context, r apitypes.ChangeEgressRequestObject) (apitypes.ChangeEgressResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids local hub egress changes"); err != nil {
		return nil, err
	}
	if s.egress == nil {
		return nil, notBuilt()
	}
	b := r.Body
	if b == nil {
		return nil, errs.Invalid(invalidTitle, "Supply the operation and the reviewed workload generation.")
	}
	q := egresscontrol.Change{Key: b.Key, Generation: b.Generation, Revision: b.Revision, OperationID: b.OperationID, Action: string(b.Action), Reason: b.Reason}
	if b.Rules != nil {
		if q.Action != "save" {
			return nil, errs.Invalid(invalidTitle, "Save the destination list before changing its operating mode.")
		}
		for _, rule := range *b.Rules {
			q.Rules = append(q.Rules, egress.Rule{Address: rule.Address, Port: rule.Port, ExpiresAt: rule.ExpiresAt})
		}
	}
	if q.Action == "trial" || q.Action == "confirm" {
		if strings.TrimSpace(b.Key) == "" || strings.TrimSpace(b.Generation) == "" || strings.TrimSpace(b.Revision) == "" || strings.TrimSpace(b.OperationID) == "" || strings.TrimSpace(b.Reason) == "" {
			return nil, errs.Invalid("Incomplete egress review", "Supply the workload, generation, revision, operation ID and written reason.")
		}
		if err := s.enforceFourEyesGateKinds(ctx, []string{"egress-enforce", "policy-enforce"}, "", []string{b.Key, "egress:" + b.Key}, fourEyesHeaderFromCtx(ctx)); err != nil {
			return nil, err
		}
	}
	v, err := s.egress.Change(ctx, q)
	if err != nil {
		return nil, err
	}
	return apitypes.ChangeEgress200JSONResponse{EgressStateJSONResponse: egressWire(v, s.egressSource)}, nil
}

func targetWire(t egress.Target) apitypes.EgressTarget {
	return apitypes.EgressTarget{Key: t.Key, Name: t.Name, Kind: t.Kind, Generation: t.Generation, Cgroup: t.Cgroup, BootID: t.BootID, Inode: strconv.FormatUint(t.Inode, 10), Enforceable: t.Enforceable, Limitation: t.Limitation}
}

func egressWire(v egresscontrol.View, source apitypes.EgressDataSource) apitypes.EgressStateJSONResponse {
	p := v.Preview
	out := apitypes.EgressStateJSONResponse{Revision: v.Revision, PolicyRevision: v.PolicyRevision, ReadOnly: v.ReadOnly, Coverage: v.Coverage, ObservedSince: v.ObservedSince,
		Status:  apitypes.EgressStatus{Mode: v.Status.Mode, Revision: v.Status.Revision, Ipv4: v.Status.IPv4, Ipv6: v.Status.IPv6, Deadline: v.Status.Deadline},
		Preview: apitypes.EgressPreview{From: p.From, Until: p.Until, Allowed: p.Allowed, Outside: p.Outside, Unknown: p.Unknown, Lost: p.Lost, Evicted: p.Evicted, Insufficient: p.Insufficient, Gaps: p.Gaps},
		Targets: make([]apitypes.EgressTarget, 0, len(v.Targets)), Rules: make([]apitypes.EgressRule, 0, len(v.Rules)), Destinations: make([]apitypes.EgressDestination, 0, len(v.Destinations))}
	if source == apitypes.EgressDataSourceLive && v.StoredOnly {
		source = apitypes.EgressDataSourceStored
	}
	if source != "" {
		out.DataSource = &source
	}
	if v.DiscoveryIssue != "" {
		out.DiscoveryIssue = &v.DiscoveryIssue
	}
	out.Actions = make([]apitypes.EgressViewActions, 0, len(v.Actions))
	for _, a := range v.Actions {
		out.Actions = append(out.Actions, apitypes.EgressViewActions(a))
	}
	if v.Target != nil {
		out.Target = new(targetWire(*v.Target))
	}
	for _, t := range v.Targets {
		out.Targets = append(out.Targets, targetWire(t))
	}
	for _, rule := range v.Rules {
		out.Rules = append(out.Rules, apitypes.EgressRule{Address: rule.Address, Port: rule.Port, ExpiresAt: rule.ExpiresAt})
	}
	for _, d := range v.Destinations {
		w := apitypes.EgressDestination{Address: d.Address, Port: d.Port, Count: d.Count, First: d.First, Last: d.Last, Attempts: make([]apitypes.EgressAttempt, 0, len(d.Attempts))}
		for _, a := range d.Attempts {
			w.Attempts = append(w.Attempts, apitypes.EgressAttempt{Address: a.Address, Port: a.Port, Count: a.Count, At: a.At, Revision: a.Revision, Verdict: a.Verdict})
		}
		out.Destinations = append(out.Destinations, w)
	}
	return out
}
