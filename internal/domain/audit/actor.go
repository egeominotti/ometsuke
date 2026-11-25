// Package audit is the record of what changed and who decided it: the seals
// a person gives and the acts Ometsuke does by itself. A seal is the only
// authority for a change to what the kernel enforces, and only an operator
// can give one: no agent and no part of Ometsuke can build a Seal.
package audit

// ActorKind says who acted.
type ActorKind string

// The kinds of actor.
const (
	// KindOperator is the person running Ometsuke, by the -operator name.
	KindOperator ActorKind = "operator"
	// KindAgent is an MCP client, by the name it gave. It can read; it can
	// never seal.
	KindAgent ActorKind = "agent"
	// KindOmetsuke is Ometsuke acting by itself, which never includes
	// killing, isolating or enforcing.
	KindOmetsuke ActorKind = "ometsuke"
)

// Actor is who acted.
type Actor struct {
	Kind ActorKind
	Name string
}

// Operator is the person running Ometsuke, under name.
func Operator(name string) Actor { return Actor{Kind: KindOperator, Name: name} }

// Agent is an MCP client, by the name it gave.
func Agent(name string) Actor { return Actor{Kind: KindAgent, Name: name} }

// Ometsuke is Ometsuke itself.
func Ometsuke() Actor { return Actor{Kind: KindOmetsuke, Name: "Ometsuke"} }
