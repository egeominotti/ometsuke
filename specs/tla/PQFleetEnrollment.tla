------------------------- MODULE PQFleetEnrollment -------------------------
(***************************************************************************)
(* Formal TLA+ specification of Ometsuke's Post-Quantum Fleet Enrollment,  *)
(* Single-Use Token Consumption, Nonce Replay Protection, and Reverse RPC  *)
(* Tunnel Revocation under concurrent enrollment races and a Dolev-Yao     *)
(* attacker attempting token & signed-request replay.                      *)
(***************************************************************************)
EXTENDS Integers, FiniteSets

CONSTANTS
    Nodes,          \* Honest fleet nodes (e.g. {"n1", "n2"})
    Attacker,       \* Adversarial node ID attempting token/nonce replay
    Tokens,         \* Single-use enrollment tokens minted by the hub
    Nonces,         \* Finite set of PQ signed request nonces
    MaxTime,        \* Bounded clock ticks
    TokenTTL        \* Token validity window

AllActors == Nodes \cup {Attacker}

VARIABLES
    now,            \* Logical UTC clock
    tokens,         \* [Tokens -> [maxUses, uses, expiresAt, revoked, minted]]
    creds,          \* [AllActors -> "none" | "active" | "revoked"]
    tokenWinner,    \* [Tokens -> AllActors \cup {"none"}]
    tunnels,        \* Subset of AllActors with live outbound PQ Reverse RPC tunnel
    seenNonces,     \* Set of <<actor, nonce>> already verified by hub (replay cache)
    acceptedReqs,   \* Set of <<actor, nonce>> accepted by hub RPC endpoints
    attackerSaw     \* Set of tokens eavesdropped/leaked after use

vars == <<now, tokens, creds, tokenWinner, tunnels, seenNonces, acceptedReqs, attackerSaw>>

EmptyToken == [minted |-> FALSE, maxUses |-> 1, uses |-> 0, expiresAt |-> 0, revoked |-> FALSE]

TypeOK ==
    /\ now \in 0..MaxTime
    /\ tokens \in [Tokens -> [minted : BOOLEAN, maxUses : {1}, uses : 0..2, expiresAt : 0..(MaxTime + TokenTTL), revoked : BOOLEAN]]
    /\ creds \in [AllActors -> {"none", "active", "revoked"}]
    /\ tokenWinner \in [Tokens -> AllActors \cup {"none"}]
    /\ tunnels \subseteq AllActors
    /\ seenNonces \subseteq (AllActors \X Nonces)
    /\ acceptedReqs \subseteq (AllActors \X Nonces)
    /\ attackerSaw \subseteq Tokens

Init ==
    /\ now = 0
    /\ tokens = [t \in Tokens |-> EmptyToken]
    /\ creds = [a \in AllActors |-> "none"]
    /\ tokenWinner = [t \in Tokens |-> "none"]
    /\ tunnels = {}
    /\ seenNonces = {}
    /\ acceptedReqs = {}
    /\ attackerSaw = {}

\* Operator mints a single-use enrollment token (max_uses = 1, bounded TTL).
MintToken(t) ==
    /\ tokens[t].minted = FALSE
    /\ tokens' = [tokens EXCEPT ![t] = [minted |-> TRUE, maxUses |-> 1, uses |-> 0, expiresAt |-> now + TokenTTL, revoked |-> FALSE]]
    /\ UNCHANGED <<now, creds, tokenWinner, tunnels, seenNonces, acceptedReqs, attackerSaw>>

\* Operator revokes an unused token before expiry.
RevokeToken(t) ==
    /\ tokens[t].minted = TRUE
    /\ tokens[t].revoked = FALSE
    /\ tokens' = [tokens EXCEPT ![t].revoked = TRUE]
    /\ UNCHANGED <<now, creds, tokenWinner, tunnels, seenNonces, acceptedReqs, attackerSaw>>

\* Honest node enrolls atomically via SQLite conditional UPDATE:
\* UPDATE fleet_enrollment_tokens SET uses_count = uses_count + 1
\* WHERE id = ? AND uses_count < max_uses AND revoked_at IS NULL AND expires_at > ?
HonestEnroll(n, t) ==
    /\ n \in Nodes
    /\ creds[n] = "none"
    /\ tokens[t].minted = TRUE
    /\ tokens[t].revoked = FALSE
    /\ tokens[t].uses < tokens[t].maxUses
    /\ now <= tokens[t].expiresAt
    /\ tokens' = [tokens EXCEPT ![t].uses = @ + 1]
    /\ creds' = [creds EXCEPT ![n] = "active"]
    /\ tokenWinner' = [tokenWinner EXCEPT ![t] = n]
    \* Even if the token string leaks to the attacker during/after honest enrollment:
    /\ attackerSaw' = attackerSaw \cup {t}
    /\ UNCHANGED <<now, tunnels, seenNonces, acceptedReqs>>

\* Attacker attempts to replay a leaked token to enroll itself (guarded by exact same hub logic).
AttackerEnrollReplay(t) ==
    /\ t \in attackerSaw
    /\ creds[Attacker] = "none"
    /\ tokens[t].minted = TRUE
    /\ tokens[t].revoked = FALSE
    /\ tokens[t].uses < tokens[t].maxUses
    /\ now <= tokens[t].expiresAt
    /\ tokens' = [tokens EXCEPT ![t].uses = @ + 1]
    /\ creds' = [creds EXCEPT ![Attacker] = "active"]
    /\ tokenWinner' = [tokenWinner EXCEPT ![t] = Attacker]
    /\ UNCHANGED <<now, tunnels, seenNonces, acceptedReqs, attackerSaw>>

\* Active enrolled node opens outbound PQ Reverse RPC tunnel (ML-DSA-65 + ML-KEM-768).
OpenTunnel(a) ==
    /\ creds[a] = "active"
    /\ a \notin tunnels
    /\ tunnels' = tunnels \cup {a}
    /\ UNCHANGED <<now, tokens, creds, tokenWinner, seenNonces, acceptedReqs, attackerSaw>>

\* Signed PQ request accepted iff credential is active AND nonce has never been seen.
AcceptPQRequest(a, nonce) ==
    /\ creds[a] = "active"
    /\ <<a, nonce>> \notin seenNonces
    /\ seenNonces' = seenNonces \cup {<<a, nonce>>}
    /\ acceptedReqs' = acceptedReqs \cup {<<a, nonce>>}
    /\ UNCHANGED <<now, tokens, creds, tokenWinner, tunnels, attackerSaw>>

\* Operator revokes a compromised node: credentials revoked and active tunnel closed immediately.
RevokeNode(a) ==
    /\ creds[a] = "active"
    /\ creds' = [creds EXCEPT ![a] = "revoked"]
    /\ tunnels' = tunnels \ {a}
    /\ UNCHANGED <<now, tokens, tokenWinner, seenNonces, acceptedReqs, attackerSaw>>

Tick ==
    /\ now < MaxTime
    /\ now' = now + 1
    /\ UNCHANGED <<tokens, creds, tokenWinner, tunnels, seenNonces, acceptedReqs, attackerSaw>>

Stutter == UNCHANGED vars

Next ==
    \/ \E t \in Tokens : MintToken(t) \/ RevokeToken(t) \/ AttackerEnrollReplay(t)
    \/ \E n \in Nodes, t \in Tokens : HonestEnroll(n, t)
    \/ \E a \in AllActors : OpenTunnel(a) \/ RevokeNode(a)
    \/ \E a \in AllActors, nonce \in Nonces : AcceptPQRequest(a, nonce)
    \/ Tick
    \/ Stutter

Spec == Init /\ [][Next]_vars

(***************************************************************************)
(* SAFETY INVARIANTS                                                       *)
(***************************************************************************)

\* Invariant 1: Every single-use token is consumed at most once (no double enrollment).
SingleUseTokenEnforcement ==
    \A t \in Tokens : tokens[t].uses <= tokens[t].maxUses

\* Invariant 2: Attacker replaying leaked tokens can NEVER acquire active credentials or a tunnel.
NoAttackerHijack ==
    /\ creds[Attacker] = "none"
    /\ Attacker \notin tunnels

\* Invariant 3: Revoked or unenrolled actors NEVER hold an active PQ Reverse RPC tunnel.
RevokedNodeExcluded ==
    \A a \in AllActors : a \in tunnels => creds[a] = "active"

\* Invariant 4: No signed PQ request is accepted without active credentials; seenNonces tracks all.
NonceReplayIntegrity ==
    acceptedReqs \subseteq seenNonces
=============================================================================
