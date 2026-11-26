// Package policy describes a kept policy, the agent's observations, and the
// evidence a person needs to change its mode.
package policy

import (
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
)

type Mode string

const (
	Enforce   Mode = "enforce"
	Watch     Mode = "watch"
	WatchOnly Mode = "watch-only"
)

type State string

const (
	Enabled       State = "enabled"
	Disabled      State = "disabled"
	LoadError     State = "load-error"
	Error         State = "error"
	Loading       State = "loading"
	Unloading     State = "unloading"
	Skipped       State = "skipped"
	PartlyEnabled State = "partly-enabled"
	Unknown       State = "unknown"
)

type HookState string

const (
	HookLoaded         HookState = "loaded"
	HookDigestRejected HookState = "digest-rejected"
	HookNotFound       HookState = "not-found"
	HookPartlyNotFound HookState = "partly-not-found"
	HookUnknown        HookState = "unknown"
)

type Hook struct {
	Section, Description string
	Index                uint32
	State                HookState
}

type Counters struct {
	Post, Signal, MonitorSignal, Override, MonitorOverride         uint64
	NotifyEnforcer, MonitorNotifyEnforcer, Set, MonitorSet, NoPost uint64
}

func (c Counters) Acted() uint64 { return c.Signal + c.Override + c.NotifyEnforcer + c.Set }
func (c Counters) HeldBack() uint64 {
	return c.MonitorSignal + c.MonitorOverride + c.MonitorNotifyEnforcer + c.MonitorSet
}

type Status struct {
	ID                             uint64
	Name, Namespace, Domain, Error string
	State                          State
	Mode                           Mode
	Hooks                          []Hook
	Counters                       Counters
	MemoryBytes                    uint64
}

type Copy struct {
	Spec                         Spec
	Hash                         string
	AddedAt, CheckedAt, LoadedAt time.Time
	Problems                     []Problem
	Enforce                      *audit.Seal
	ResetAt, ResetSealAt         time.Time
	Binding                      LoadBinding
}

// LoadBinding identifies a kept text read back after its successful load.
type LoadBinding struct {
	Socket, Session, Namespace, Domain, Hash string
	PolicyID                                 uint64
}

type Policy struct {
	Name    string
	Copy    *Copy
	Status  *Status
	Session string
	// Ambiguous is true when the agent lists multiple policies under this name.
	Ambiguous bool
}

// SameLoad reports whether the displayed status is the instance Ometsuke
// read back for this exact text on this connection.
func (p Policy) SameLoad() bool {
	if p.Ambiguous || p.Copy == nil || p.Status == nil || p.Session == "" {
		return false
	}
	b, s := p.Copy.Binding, p.Status
	return b.Session == p.Session && b.PolicyID != 0 && b.PolicyID == s.ID && b.Domain == s.Domain &&
		b.Namespace == s.Namespace && b.Hash != "" && b.Hash == p.Copy.Hash && s.Name == p.Copy.Spec.Name && s.Name == p.Name
}
