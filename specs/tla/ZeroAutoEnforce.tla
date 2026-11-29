--------------------------- MODULE ZeroAutoEnforce ---------------------------
(***************************************************************************)
(* Formal TLA+ specification of Ometsuke's Zero Automatic Enforcement &    *)
(* Fleet Canary Policy Rollout invariant under adversarial AI/MCP agents   *)
(* and asynchronous, reordering, duplicating fleet networks.               *)
(***************************************************************************)
EXTENDS Integers, FiniteSets

CONSTANTS
    Nodes,          \* Managed Linux fleet nodes (e.g. {"n1", "n2", "n3"})
    Policies,       \* Curated TracingPolicies (e.g. {"ai-cred", "shell-esc"})
    Agents,         \* Autonomous AI / MCP agents (read-only + proposals only)
    MaxRev          \* Bounded revision counter

Modes == {"absent", "monitor", "enforce"}

VARIABLES
    desired,        \* Hub desired state: [Policies -> [mode, rev, sealedByHuman]]
    nodeState,      \* Applied eBPF kernel state per node: [Nodes -> [Policies -> [mode, rev]]]
    netMsgs,        \* Asynchronous network bag/set of in-flight sync messages (reordering/dup)
    proposals,      \* Non-binding AI/MCP agent proposals waiting for human review
    humanSeals      \* Set of <<policy, rev>> explicitly sealed by a human operator

vars == <<desired, nodeState, netMsgs, proposals, humanSeals>>

TypeOK ==
    /\ desired \in [Policies -> [mode : Modes, rev : 0..MaxRev, sealedByHuman : BOOLEAN]]
    /\ nodeState \in [Nodes -> [Policies -> [mode : Modes, rev : 0..MaxRev]]]
    /\ humanSeals \subseteq (Policies \X (1..MaxRev))

Init ==
    /\ desired = [p \in Policies |-> [mode |-> "absent", rev |-> 0, sealedByHuman |-> FALSE]]
    /\ nodeState = [n \in Nodes |-> [p \in Policies |-> [mode |-> "absent", rev |-> 0]]]
    /\ netMsgs = {}
    /\ proposals = {}
    /\ humanSeals = {}

\* Autonomous AI / MCP agent emits a non-binding proposal (even maliciously asking for enforce).
AgentPropose(a, p, wantMode) ==
    /\ wantMode \in {"monitor", "enforce"}
    /\ proposals' = proposals \cup {[agent |-> a, policy |-> p, mode |-> wantMode]}
    /\ UNCHANGED <<desired, nodeState, netMsgs, humanSeals>>

\* Fleet Canary Rollout controller stages policies across a canary subset of nodes.
\* Domain invariant (internal/app/fleet/rollout.go): ALWAYS monitor-only; enforce refused.
CanaryStageMonitor(p, canarySubset) ==
    /\ canarySubset \subseteq Nodes
    /\ canarySubset # {}
    /\ desired[p].rev < MaxRev
    /\ LET nextRev == desired[p].rev + 1
           newMsgs == {[to |-> n, policy |-> p, mode |-> "monitor", rev |-> nextRev] : n \in canarySubset}
       IN  /\ desired' = [desired EXCEPT ![p] = [mode |-> "monitor", rev |-> nextRev, sealedByHuman |-> FALSE]]
           /\ netMsgs' = netMsgs \cup newMsgs
           /\ UNCHANGED <<nodeState, proposals, humanSeals>>

\* Human operator explicitly seals promotion to enforce for an exact revision.
HumanSealEnforce(p) ==
    /\ desired[p].mode = "monitor"
    /\ desired[p].rev < MaxRev
    /\ LET nextRev == desired[p].rev + 1
           newMsgs == {[to |-> n, policy |-> p, mode |-> "enforce", rev |-> nextRev] : n \in Nodes}
       IN  /\ humanSeals' = humanSeals \cup {<<p, nextRev>>}
           /\ desired' = [desired EXCEPT ![p] = [mode |-> "enforce", rev |-> nextRev, sealedByHuman |-> TRUE]]
           /\ netMsgs' = netMsgs \cup newMsgs
           /\ UNCHANGED <<nodeState, proposals>>

\* Human operator returns an enforced policy back to monitor (watch) mode.
HumanReturnToWatch(p) ==
    /\ desired[p].mode = "enforce"
    /\ desired[p].rev < MaxRev
    /\ LET nextRev == desired[p].rev + 1
           newMsgs == {[to |-> n, policy |-> p, mode |-> "monitor", rev |-> nextRev] : n \in Nodes}
       IN  /\ desired' = [desired EXCEPT ![p] = [mode |-> "monitor", rev |-> nextRev, sealedByHuman |-> FALSE]]
           /\ netMsgs' = netMsgs \cup newMsgs
           /\ UNCHANGED <<nodeState, proposals, humanSeals>>

\* Asynchronous node sync: delivers any in-flight message (models arbitrary reordering & duplication).
\* Node rejects stale revisions to enforce monotonic revision application.
NodeApplySync(m) ==
    /\ m \in netMsgs
    /\ m.rev > nodeState[m.to][m.policy].rev
    /\ nodeState' = [nodeState EXCEPT ![m.to][m.policy] = [mode |-> m.mode, rev |-> m.rev]]
    /\ UNCHANGED <<desired, netMsgs, proposals, humanSeals>>

Stutter == UNCHANGED vars

Next ==
    \/ \E a \in Agents, p \in Policies, m \in {"monitor", "enforce"} : AgentPropose(a, p, m)
    \/ \E p \in Policies, sub \in SUBSET Nodes : CanaryStageMonitor(p, sub)
    \/ \E p \in Policies : HumanSealEnforce(p) \/ HumanReturnToWatch(p)
    \/ \E m \in netMsgs : NodeApplySync(m)
    \/ Stutter

Spec == Init /\ [][Next]_vars

(***************************************************************************)
(* SAFETY INVARIANTS                                                       *)
(***************************************************************************)

\* Hard Rule #3: NO fleet node EVER runs a policy in enforce mode without an explicit human seal
\* for that exact (policy, revision), regardless of AI/MCP agent activity or network reordering.
ZeroAutoEnforceInvariant ==
    \A n \in Nodes, p \in Policies :
        nodeState[n][p].mode = "enforce" => <<p, nodeState[n][p].rev>> \in humanSeals

\* Hub desired state never records enforce without sealedByHuman = TRUE.
DesiredEnforceRequiresHumanSeal ==
    \A p \in Policies :
        desired[p].mode = "enforce" =>
            /\ desired[p].sealedByHuman = TRUE
            /\ <<p, desired[p].rev>> \in humanSeals

\* Monotonic revision property: a node never regresses to an older policy revision.
MonotonicPolicyRevision ==
    [][\A n \in Nodes, p \in Policies :
        nodeState'[n][p].rev >= nodeState[n][p].rev]_vars
=============================================================================
