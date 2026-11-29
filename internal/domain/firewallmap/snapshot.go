// Package firewallmap models a real-time split view of workloads, eBPF cgroup
// firewall gates, outbound network flows and listening sockets.
package firewallmap

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// Verdict classifies an observed network flow across the firewall boundary.
type Verdict string

const (
	VerdictAllowed  Verdict = "allowed"
	VerdictObserved Verdict = "observed"
	VerdictFlagged  Verdict = "flagged"
	VerdictBlocked  Verdict = "blocked"
)

// SocketInfo describes one live socket read from /proc/net/{tcp,tcp6,udp}.
type SocketInfo struct {
	Protocol   string
	LocalAddr  string
	LocalPort  int
	RemoteAddr string
	RemotePort int
	State      string
	Scope      string
}

// WorkloadGate summarizes one workload protected or observed by the eBPF firewall.
type WorkloadGate struct {
	Key       string
	Name      string
	Kind      string
	Mode      string
	RuleCount int
	Flows     int
	Flagged   int
	Blocked   int
}

// FlowEdge links a source workload/process through the firewall gate to a destination endpoint.
type FlowEdge struct {
	ID           string
	Workload     string
	WorkloadKind string
	ContainerID  string
	PID          uint32
	Binary       string
	Protocol     string
	DestAddr     string
	DestPort     int
	DestClass    string
	Verdict      Verdict
	Policy       string
	Hook         string
	Hits         int
	LastAt       time.Time
}

// Snapshot is one complete real-time firewall topology snapshot.
type Snapshot struct {
	CapturedAt       time.Time
	Hostname         string
	Live             bool
	TotalFlows       int
	AllowedFlows     int
	ObservedFlows    int
	FlaggedFlows     int
	BlockedFlows     int
	TotalListeners   int
	ExposedListeners int
	Workloads        []WorkloadGate
	Flows            []FlowEdge
	Listeners        []SocketInfo
}

// BuildSnapshot combines live host sockets, workload gates and recent Tetragon network entries.
func BuildSnapshot(now time.Time, host string, live bool, sockets []SocketInfo, gates []WorkloadGate, entries []ledger.Entry, containerNames map[ledger.ContainerID]string) Snapshot {
	snap := Snapshot{
		CapturedAt: now,
		Hostname:   host,
		Live:       live,
		Workloads:  slices.Clone(gates),
		Flows:      []FlowEdge{},
		Listeners:  []SocketInfo{},
	}

	byWorkload := make(map[string]*WorkloadGate, len(snap.Workloads))
	for i := range snap.Workloads {
		byWorkload[snap.Workloads[i].Name] = &snap.Workloads[i]
	}

	listeningPorts := make(map[int]bool)
	for _, sk := range sockets {
		if sk.State == "LISTEN" {
			snap.Listeners = append(snap.Listeners, sk)
			listeningPorts[sk.LocalPort] = true
			if sk.Scope == "exposed" {
				snap.ExposedListeners++
			}
		}
	}
	slices.SortFunc(snap.Listeners, func(a, b SocketInfo) int {
		if a.Scope != b.Scope {
			if a.Scope == "exposed" {
				return -1
			}
			return 1
		}
		return a.LocalPort - b.LocalPort
	})
	snap.TotalListeners = len(snap.Listeners)

	flowMap := make(map[string]*FlowEdge)

	// 1. Add recent Tetragon network events (tcp_connect, socket_create, socket_listen)
	for _, e := range entries {
		hook := strings.ToLower(e.Hook)
		if !strings.Contains(hook, "tcp_") && !strings.Contains(hook, "socket") {
			continue
		}
		destAddr, destPort := parseEndpoint(e.Args)
		if destAddr == "" {
			destAddr = "socket"
		}
		workload := e.Node
		wKind := "host"
		cid := string(e.Process.Container)
		if cid != "" {
			wKind = "container"
			if name := containerNames[e.Process.Container]; name != "" {
				workload = name
			} else if len(cid) > 12 {
				workload = cid[:12]
			} else {
				workload = cid
			}
		}
		verdict := classifyVerdict(e, destAddr, destPort)
		proto := "tcp"
		if strings.Contains(hook, "socket_create") {
			proto = "raw"
		}
		destClass := classifyDest(destAddr, destPort)
		key := fmt.Sprintf("%s|%s|%s|%d|%s", workload, e.Process.Binary, destAddr, destPort, hook)
		if f, ok := flowMap[key]; ok {
			f.Hits++
			if e.At.After(f.LastAt) {
				f.LastAt = e.At
			}
			if verdictRank(verdict) > verdictRank(f.Verdict) {
				f.Verdict = verdict
			}
			continue
		}
		flowMap[key] = &FlowEdge{
			ID:           key,
			Workload:     workload,
			WorkloadKind: wKind,
			ContainerID:  cid,
			PID:          e.Process.PID,
			Binary:       e.Process.Binary,
			Protocol:     proto,
			DestAddr:     destAddr,
			DestPort:     destPort,
			DestClass:    destClass,
			Verdict:      verdict,
			Policy:       e.Policy,
			Hook:         e.Hook,
			Hits:         1,
			LastAt:       e.At,
		}
	}

	// 2. Also surface currently ESTABLISHED outbound host sockets not already in Tetragon window
	seenDest := make(map[string]bool, len(flowMap))
	for _, f := range flowMap {
		seenDest[fmt.Sprintf("%s:%d", f.DestAddr, f.DestPort)] = true
	}
	for _, sk := range sockets {
		if sk.State != "ESTABLISHED" || sk.RemotePort == 0 {
			continue
		}
		// Skip server-side halves of accepted connections to local listening ports.
		if listeningPorts[sk.LocalPort] && sk.RemotePort >= 32768 {
			continue
		}
		if seenDest[fmt.Sprintf("%s:%d", sk.RemoteAddr, sk.RemotePort)] {
			continue
		}
		key := fmt.Sprintf("%s|host-socket|%s|%d|proc_net", host, sk.RemoteAddr, sk.RemotePort)
		if f, exists := flowMap[key]; exists {
			f.Hits++
			continue
		}
		flowMap[key] = &FlowEdge{
			ID:           key,
			Workload:     host,
			WorkloadKind: "host",
			Binary:       "kernel-socket",
			Protocol:     sk.Protocol,
			DestAddr:     sk.RemoteAddr,
			DestPort:     sk.RemotePort,
			DestClass:    classifyDest(sk.RemoteAddr, sk.RemotePort),
			Verdict:      VerdictAllowed,
			Policy:       "host-established",
			Hook:         "proc/net/" + sk.Protocol,
			Hits:         1,
			LastAt:       now,
		}
	}

	for _, f := range flowMap {
		snap.Flows = append(snap.Flows, *f)
		switch f.Verdict {
		case VerdictAllowed:
			snap.AllowedFlows++
		case VerdictObserved:
			snap.ObservedFlows++
		case VerdictFlagged:
			snap.FlaggedFlows++
		case VerdictBlocked:
			snap.BlockedFlows++
		}
		wg, ok := byWorkload[f.Workload]
		if !ok {
			snap.Workloads = append(snap.Workloads, WorkloadGate{
				Key:  f.WorkloadKind + ":" + f.Workload,
				Name: f.Workload,
				Kind: f.WorkloadKind,
				Mode: "observe",
			})
			wg = &snap.Workloads[len(snap.Workloads)-1]
			byWorkload[f.Workload] = wg
		}
		wg.Flows += f.Hits
		if f.Verdict == VerdictFlagged {
			wg.Flagged += f.Hits
		}
		if f.Verdict == VerdictBlocked {
			wg.Blocked += f.Hits
		}
	}

	slices.SortFunc(snap.Flows, func(a, b FlowEdge) int {
		if d := verdictRank(b.Verdict) - verdictRank(a.Verdict); d != 0 {
			return d
		}
		if d := b.Hits - a.Hits; d != 0 {
			return d
		}
		return b.LastAt.Compare(a.LastAt)
	})
	if len(snap.Flows) > 80 {
		snap.Flows = snap.Flows[:80]
	}
	slices.SortFunc(snap.Workloads, func(a, b WorkloadGate) int {
		if d := (b.Blocked + b.Flagged) - (a.Blocked + a.Flagged); d != 0 {
			return d
		}
		if d := b.Flows - a.Flows; d != 0 {
			return d
		}
		return strings.Compare(a.Name, b.Name)
	})
	snap.TotalFlows = len(snap.Flows)
	return snap
}
