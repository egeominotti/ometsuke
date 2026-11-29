-------------------------- MODULE ReverseRPCBroker --------------------------
(***************************************************************************)
(* Formal TLA+ specification of Ometsuke's Outbound Post-Quantum Reverse   *)
(* Live RPC Broker (internal/app/fleet/broker.go).                         *)
(*                                                                         *)
(* Models:                                                                 *)
(*  - Multiple enrolled Linux fleet nodes with outbound poll tunnels.      *)
(*  - Hub dispatching RPC calls to specific target nodes.                  *)
(*  - Compromised peer node attempting cross-node RPC reply spoofing using *)
(*    an observed in-flight RequestID.                                     *)
(*  - Concurrent tunnel close / revocation while calls are in flight.      *)
(*  - Single-reply delivery and bounded termination (no hung hub callers). *)
(***************************************************************************)
EXTENDS Integers, FiniteSets

CONSTANTS
    Nodes,          \* Managed fleet nodes (e.g. {"n1", "n2"})
    CallIDs         \* Bounded set of RPC request identifiers

CallStates == {"unused", "pending", "replied", "aborted"}

VARIABLES
    tunnelOpen,     \* [Nodes -> BOOLEAN] whether node currently has a live outbound tunnel
    revoked,        \* Subset of Nodes revoked by operator
    calls,          \* [CallIDs -> [state, target, repliedBy, replyCount]]
    seenCallIDs     \* CallIDs visible on wire (potentially observed by a compromised peer)

vars == <<tunnelOpen, revoked, calls, seenCallIDs>>

EmptyCall == [state |-> "unused", target |-> "none", repliedBy |-> "none", replyCount |-> 0]

TypeOK ==
    /\ tunnelOpen \in [Nodes -> BOOLEAN]
    /\ revoked \subseteq Nodes
    /\ calls \in [CallIDs -> [
           state      : CallStates,
           target     : Nodes \cup {"none"},
           repliedBy  : Nodes \cup {"none"},
           replyCount : 0..2
       ]]
    /\ seenCallIDs \subseteq CallIDs

Init ==
    /\ tunnelOpen = [n \in Nodes |-> FALSE]
    /\ revoked = {}
    /\ calls = [c \in CallIDs |-> EmptyCall]
    /\ seenCallIDs = {}

\* An unrevoked node opens its outbound long-poll Reverse RPC tunnel.
PollConnect(n) ==
    /\ n \notin revoked
    /\ tunnelOpen[n] = FALSE
    /\ tunnelOpen' = [tunnelOpen EXCEPT ![n] = TRUE]
    /\ UNCHANGED <<revoked, calls, seenCallIDs>>

\* Hub dispatches a new RPC call to a node with an active tunnel.
HubDispatchCall(c, n) ==
    /\ calls[c].state = "unused"
    /\ tunnelOpen[n] = TRUE
    /\ n \notin revoked
    /\ calls' = [calls EXCEPT ![c] = [state |-> "pending", target |-> n, repliedBy |-> "none", replyCount |-> 0]]
    /\ seenCallIDs' = seenCallIDs \cup {c}
    /\ UNCHANGED <<tunnelOpen, revoked>>

\* Broker DeliverReply: MUST enforce BOTH pending state AND sender = target node!
\* (Without sender = calls[c].target, a compromised peer node can spoof another node's reply!)
DeliverReply(c, sender) ==
    /\ c \in seenCallIDs
    /\ sender \notin revoked
    /\ calls[c].state = "pending"
    /\ sender = calls[c].target
    /\ calls' = [calls EXCEPT ![c].state = "replied",
                              ![c].repliedBy = sender,
                              ![c].replyCount = @ + 1]
    /\ UNCHANGED <<tunnelOpen, revoked, seenCallIDs>>

\* Call times out cleanly before receiving a reply.
CallTimeout(c) ==
    /\ calls[c].state = "pending"
    /\ calls' = [calls EXCEPT ![c].state = "aborted"]
    /\ UNCHANGED <<tunnelOpen, revoked, seenCallIDs>>

\* Operator revokes a node: CloseNode terminates its tunnel and aborts all in-flight calls for n.
CloseAndRevokeNode(n) ==
    /\ n \notin revoked
    /\ revoked' = revoked \cup {n}
    /\ tunnelOpen' = [tunnelOpen EXCEPT ![n] = FALSE]
    /\ calls' = [c \in CallIDs |->
           IF calls[c].state = "pending" /\ calls[c].target = n
           THEN [calls[c] EXCEPT !.state = "aborted"]
           ELSE calls[c]]
    /\ UNCHANGED seenCallIDs

Stutter == UNCHANGED vars

Next ==
    \/ \E n \in Nodes : PollConnect(n) \/ CloseAndRevokeNode(n)
    \/ \E c \in CallIDs, n \in Nodes : HubDispatchCall(c, n) \/ DeliverReply(c, n)
    \/ \E c \in CallIDs : CallTimeout(c)
    \/ Stutter

Spec == Init /\ [][Next]_vars /\ \A c \in CallIDs : WF_vars(CallTimeout(c))

(***************************************************************************)
(* SAFETY INVARIANTS                                                       *)
(***************************************************************************)

\* Invariant 1: NoCrossNodeDelivery — a hub caller waiting for node A NEVER accepts a reply
\* authenticated as node B (blocks cross-node RPC reply spoofing!).
NoCrossNodeDelivery ==
    \A c \in CallIDs :
        calls[c].state = "replied" => calls[c].repliedBy = calls[c].target

\* Invariant 2: At most one reply is ever delivered to any RPC call.
SingleReplyPerCall ==
    \A c \in CallIDs : calls[c].replyCount <= 1

\* Invariant 3: Revoked nodes never hold an open tunnel or pending RPC call.
RevokedNodeNeverActive ==
    \A n \in revoked :
        /\ tunnelOpen[n] = FALSE
        /\ \A c \in CallIDs : ~(calls[c].state = "pending" /\ calls[c].target = n)

(***************************************************************************)
(* TEMPORAL PROPERTIES                                                     *)
(***************************************************************************)

\* Action Property: Once an RPC call finishes (replied or aborted), its result is immutable.
CallResultImmutable ==
    [][\A c \in CallIDs :
        calls[c].state \in {"replied", "aborted"} => calls'[c] = calls[c]]_vars

\* Liveness Property: Under weak fairness on timeout, no hub RPC caller ever hangs forever.
EveryCallEventuallyTerminates ==
    \A c \in CallIDs :
        (calls[c].state = "pending") ~> (calls[c].state \in {"replied", "aborted"})
=============================================================================
