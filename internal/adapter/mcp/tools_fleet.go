package mcp

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/egeominotti/ometsuke/internal/adapter/mcp/protocol"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
)

type fleetNodesArgs struct {
	Q       string `json:"q,omitempty"`
	Cluster string `json:"cluster,omitempty"`
	Status  string `json:"status,omitempty"`
	Cursor  string `json:"cursor,omitempty"`
	Limit   int    `json:"limit,omitempty"`
}

type optionalNodeArgs struct {
	NodeID string `json:"node_id,omitempty"`
}

func (t tools) fleetTools() {
	register(t, protocol.FleetNodes, "List enrolled Post-Quantum fleet nodes with live tunnel status, crypto suite, DFIR risk, hardening score, and aggregate cluster totals.", schema[fleetNodesArgs](), func(ctx context.Context, args fleetNodesArgs) (any, error) {
		if t.FleetNodes == nil {
			return domainfleet.NodePage{Nodes: []domainfleet.Node{}}, nil
		}
		return t.FleetNodes(ctx, domainfleet.NodeQuery{
			Q:       args.Q,
			Cluster: args.Cluster,
			Status:  args.Status,
			Cursor:  args.Cursor,
			Limit:   args.Limit,
		})
	})
}

func (t tools) callRemoteRPC(ctx context.Context, nodeID, method string, params any) (any, bool, error) {
	nid := strings.TrimSpace(nodeID)
	if nid == "" {
		return nil, false, nil
	}
	if err := domainfleet.ValidateNodeID(domainfleet.NodeID(nid)); err != nil {
		return nil, true, err
	}
	if t.FleetRPC == nil {
		return nil, true, errs.NotConfigured("Remote fleet RPC unavailable", "This instance has no connected fleet RPC broker.")
	}
	var raw json.RawMessage
	if params != nil {
		b, err := json.Marshal(params)
		if err != nil {
			return nil, true, err
		}
		raw = b
	}
	rep, err := t.FleetRPC(ctx, domainfleet.NodeID(nid), method, raw)
	if err != nil {
		return nil, true, err
	}
	if rep.Status >= 400 {
		return nil, true, errs.Unavailable("Remote node returned error", rep.Error)
	}
	var decoded any
	if err := json.Unmarshal(rep.Payload, &decoded); err != nil {
		return nil, true, err
	}
	return decoded, true, nil
}
