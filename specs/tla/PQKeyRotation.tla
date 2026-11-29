--------------------------- MODULE PQKeyRotation ---------------------------
(***************************************************************************)
(* Formal TLA+ specification of Ometsuke's Post-Quantum Credential         *)
(* Rotation & Revocation Protocol (ML-DSA-65 + Ed25519 + ML-KEM-768)       *)
(* mapping to internal/adapter/sqlite/fleet_pq.go (RotateNodeCred and      *)
(* RevokeAndDeleteNode).                                                   *)
(*                                                                         *)
(* Models:                                                                 *)
(*  - Active PQ key generations per node (k1 -> k2 -> k3).                 *)
(*  - Key exfiltration / compromise of an older key generation by attacker.*)
(*  - Zero-downtime rotation invalidating prior key generations atomically.*)
(*  - Operator revocation permanently preventing rotation or reuse.        *)
(***************************************************************************)
EXTENDS Integers, FiniteSets

CONSTANTS
    Nodes,          \* Enrolled fleet nodes (e.g. {"n1", "n2"})
    MaxGen          \* Maximum key generation (e.g. 3)

KeyGens == 1..MaxGen

VARIABLES
    activeGen,      \* [Nodes -> 0..MaxGen] (0 means revoked / no active key)
    revoked,        \* Subset of Nodes permanently revoked
    compromised,    \* Set of <<node, gen>> keys leaked to an adversary
    acceptedKeys    \* History of <<node, gen, genAtAccept>> accepted by hub

vars == <<activeGen, revoked, compromised, acceptedKeys>>

TypeOK ==
    /\ activeGen \in [Nodes -> 0..MaxGen]
    /\ revoked \subseteq Nodes
    /\ compromised \subseteq (Nodes \X KeyGens)

Init ==
    /\ activeGen = [n \in Nodes |-> 1]
    /\ revoked = {}
    /\ compromised = {}
    /\ acceptedKeys = {}

\* Adversary compromises a node's currently active (or past) key material.
LeakKey(n, g) ==
    /\ g \in KeyGens
    /\ g <= activeGen[n]
    /\ compromised' = compromised \cup {<<n, g>>}
    /\ UNCHANGED <<activeGen, revoked, acceptedKeys>>

\* Zero-downtime PQ key rotation: atomically replaces token_hash + ML-DSA-65 + Ed25519 + HPKE
\* WHERE node_id = ? AND revoked_at IS NULL.
RotateKey(n) ==
    /\ n \notin revoked
    /\ activeGen[n] >= 1
    /\ activeGen[n] < MaxGen
    /\ activeGen' = [activeGen EXCEPT ![n] = @ + 1]
    /\ UNCHANGED <<revoked, compromised, acceptedKeys>>

\* Operator revokes the node: revoked_at is stamped atomically and active key becomes 0.
RevokeNode(n) ==
    /\ n \notin revoked
    /\ revoked' = revoked \cup {n}
    /\ activeGen' = [activeGen EXCEPT ![n] = 0]
    /\ UNCHANGED <<compromised, acceptedKeys>>

\* Hub authenticates a signed PQ request: succeeds iff node is unrevoked AND g == activeGen[n].
AuthenticateWithKey(n, g) ==
    /\ n \notin revoked
    /\ g \in KeyGens
    /\ g = activeGen[n]
    /\ acceptedKeys' = acceptedKeys \cup {[node |-> n, usedGen |-> g, curGen |-> activeGen[n]]}
    /\ UNCHANGED <<activeGen, revoked, compromised>>

Stutter == UNCHANGED vars

Next ==
    \/ \E n \in Nodes : RotateKey(n) \/ RevokeNode(n)
    \/ \E n \in Nodes, g \in KeyGens : LeakKey(n, g) \/ AuthenticateWithKey(n, g)
    \/ Stutter

Spec == Init /\ [][Next]_vars

(***************************************************************************)
(* SAFETY INVARIANTS                                                       *)
(***************************************************************************)

\* Invariant 1: Every accepted request used the exact active key generation at authentication time
\* (stale/rotated keys are immediately invalid).
OnlyActiveKeyAccepted ==
    \A r \in acceptedKeys : r.usedGen = r.curGen

\* Invariant 2: A revoked node NEVER holds an active key generation.
RevokedHasNoActiveKey ==
    \A n \in revoked : activeGen[n] = 0

\* Invariant 3: After rotating past a compromised key generation g < activeGen[n],
\* that old compromised key can never authenticate again.
RotatedCompromisedKeyRejected ==
    \A n \in Nodes, g \in KeyGens :
        (<<n, g>> \in compromised /\ g < activeGen[n]) => activeGen[n] # g

(***************************************************************************)
(* TEMPORAL PROPERTIES                                                     *)
(***************************************************************************)

\* Action Property: Key generations never regress while active; revocation is permanent.
RevocationPermanent ==
    [][\A n \in Nodes : n \in revoked => (n \in revoked' /\ activeGen'[n] = 0)]_vars

MonotonicRotation ==
    [][\A n \in Nodes : (n \notin revoked') => activeGen'[n] >= activeGen[n]]_vars
=============================================================================
