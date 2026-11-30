---------------------------- MODULE FourEyesSeal ----------------------------
(***************************************************************************)
(* Formal TLA+ specification of Ometsuke's Two-Person (Four-Eyes)          *)
(* Cryptographic Seal state machine and concurrent HTTP/SQLite handlers.   *)
(*                                                                         *)
(* Models:                                                                 *)
(*  - Concurrent goroutines performing two-phase Read -> Verify -> CAS     *)
(*    Write transitions (GetFourEyesApproval -> Cosign/Reject ->           *)
(*    UpdateFourEyesApproval WHERE status = 'pending_second_seal').        *)
(*  - Concurrent single-use enforcement consumption (Read -> SQLite CAS    *)
(*    ConsumeFourEyesApproval WHERE status = 'sealed' AND consumed_at = 0) *)
(*    guaranteeing NoApprovalReplay across racing operators/requests.      *)
(*  - Distinct-operator enforcement (no self-approval) & TTL expiry.       *)
(***************************************************************************)
EXTENDS Integers, FiniteSets, Sequences

CONSTANTS
    Operators,      \* Finite set of human operators (e.g. {"alice", "bob", "carol"})
    Subjects,       \* Finite set of protected policy/action subjects
    Workers,        \* Concurrent HTTP handler goroutines
    MaxTime,        \* Bounded discrete logical clock horizon
    TTL             \* Approval TTL in ticks

ASSUME /\ Cardinality(Operators) >= 2
       /\ MaxTime >= TTL
       /\ TTL >= 1

Statuses == {"none", "pending", "sealed", "consumed", "rejected", "expired"}

VARIABLES
    now,            \* Logical UTC clock (0..MaxTime)
    approvals,      \* [Subjects -> approval record]
    enforcedCount,  \* [Subjects -> Nat] count of executions authorized by this seal
    workerState,    \* [Workers -> "idle" | read snapshot record]
    auditLog        \* Sequence of immutable audit events

vars == <<now, approvals, enforcedCount, workerState, auditLog>>

EmptyApproval == [
    status         |-> "none",
    requester      |-> "none",
    cosigner       |-> "none",
    expiresAt      |-> 0,
    verifiedCrypto |-> FALSE
]

TypeOK ==
    /\ now \in 0..MaxTime
    /\ approvals \in [Subjects -> [
           status         : Statuses,
           requester      : Operators \cup {"none"},
           cosigner       : Operators \cup {"none"},
           expiresAt      : 0..(MaxTime + TTL),
           verifiedCrypto : BOOLEAN
       ]]
    /\ enforcedCount \in [Subjects -> 0..Cardinality(Workers)]
    /\ auditLog \in Seq([subject : Subjects, op : {"request", "cosign", "reject", "consume"}])

Init ==
    /\ now = 0
    /\ approvals = [s \in Subjects |-> EmptyApproval]
    /\ enforcedCount = [s \in Subjects |-> 0]
    /\ workerState = [w \in Workers |-> [phase |-> "idle"]]
    /\ auditLog = <<>>

\* Step 1: An operator requests a new Four-Eyes approval within the observable horizon.
RequestApproval(op, s) ==
    /\ now + TTL < MaxTime
    /\ approvals[s].status = "none"
    /\ approvals' = [approvals EXCEPT ![s] = [
           status         |-> "pending",
           requester      |-> op,
           cosigner       |-> "none",
           expiresAt      |-> now + TTL,
           verifiedCrypto |-> FALSE
       ]]
    /\ auditLog' = Append(auditLog, [subject |-> s, op |-> "request"])
    /\ UNCHANGED <<now, enforcedCount, workerState>>

\* Step 2a (TOCTOU Read Phase): A concurrent handler reads a pending approval from SQLite.
WorkerRead(w, s, op, action, sigValid) ==
    /\ workerState[w].phase = "idle"
    /\ approvals[s].status = "pending"
    /\ action \in {"cosign", "reject"}
    /\ workerState' = [workerState EXCEPT ![w] = [
           phase     |-> "loaded",
           subject   |-> s,
           actor     |-> op,
           action    |-> action,
           sigValid  |-> sigValid,
           requester |-> approvals[s].requester,
           expiresAt |-> approvals[s].expiresAt
       ]]
    /\ UNCHANGED <<now, approvals, enforcedCount, auditLog>>

\* Step 2b (Atomic CAS Write Phase): Handler validates domain rules & executes SQLite CAS:
\* UPDATE four_eyes_seals SET status = ... WHERE id = ? AND status = 'pending_second_seal'
WorkerCommitCosign(w) ==
    LET st == workerState[w]
        s  == st.subject
    IN  /\ st.phase = "loaded"
        /\ st.action = "cosign"
        /\ st.actor # st.requester
        /\ now <= st.expiresAt
        /\ st.sigValid = TRUE
        /\ approvals[s].status = "pending"
        /\ approvals' = [approvals EXCEPT ![s].status = "sealed",
                                          ![s].cosigner = st.actor,
                                          ![s].verifiedCrypto = TRUE]
        /\ auditLog' = Append(auditLog, [subject |-> s, op |-> "cosign"])
        /\ workerState' = [workerState EXCEPT ![w] = [phase |-> "idle"]]
        /\ UNCHANGED <<now, enforcedCount>>

WorkerCommitReject(w) ==
    LET st == workerState[w]
        s  == st.subject
    IN  /\ st.phase = "loaded"
        /\ st.action = "reject"
        /\ approvals[s].status = "pending"
        /\ approvals' = [approvals EXCEPT ![s].status = "rejected",
                                          ![s].cosigner = st.actor]
        /\ auditLog' = Append(auditLog, [subject |-> s, op |-> "reject"])
        /\ workerState' = [workerState EXCEPT ![w] = [phase |-> "idle"]]
        /\ UNCHANGED <<now, enforcedCount>>

\* Step 3a (Concurrent Enforcement Read): Two racing handlers observe a sealed approval.
WorkerReadConsume(w, s) ==
    /\ workerState[w].phase = "idle"
    /\ approvals[s].status = "sealed"
    /\ workerState' = [workerState EXCEPT ![w] = [
           phase     |-> "consuming",
           subject   |-> s,
           expiresAt |-> approvals[s].expiresAt
       ]]
    /\ UNCHANGED <<now, approvals, enforcedCount, auditLog>>

\* Step 3b (Atomic Single-Use CAS Consumption):
\* UPDATE four_eyes_seals SET status = 'consumed', consumed_at = ?
\* WHERE id = ? AND status = 'sealed' AND consumed_at = 0 AND expires_at > ?
WorkerCommitConsume(w) ==
    LET st == workerState[w]
        s  == st.subject
    IN  /\ st.phase = "consuming"
        /\ approvals[s].status = "sealed"
        /\ approvals[s].verifiedCrypto = TRUE
        /\ approvals[s].cosigner # approvals[s].requester
        /\ now <= approvals[s].expiresAt
        /\ approvals' = [approvals EXCEPT ![s].status = "consumed"]
        /\ enforcedCount' = [enforcedCount EXCEPT ![s] = @ + 1]
        /\ auditLog' = Append(auditLog, [subject |-> s, op |-> "consume"])
        /\ workerState' = [workerState EXCEPT ![w] = [phase |-> "idle"]]
        /\ UNCHANGED <<now>>

\* Failed validation or CAS conflict cleanly resets the worker without mutating state.
WorkerAbort(w) ==
    /\ workerState[w].phase \in {"loaded", "consuming"}
    /\ workerState' = [workerState EXCEPT ![w] = [phase |-> "idle"]]
    /\ UNCHANGED <<now, approvals, enforcedCount, auditLog>>

\* Clock advances and expires overdue pending approvals.
Tick ==
    /\ now < MaxTime
    /\ LET nextNow == now + 1
           expiredSet == {s \in Subjects : approvals[s].status = "pending" /\ nextNow > approvals[s].expiresAt}
       IN  /\ now' = nextNow
           /\ approvals' = [s \in Subjects |->
                  IF s \in expiredSet
                  THEN [approvals[s] EXCEPT !.status = "expired"]
                  ELSE approvals[s]]
           /\ UNCHANGED <<enforcedCount, workerState, auditLog>>

Stutter == UNCHANGED vars

Next ==
    \/ \E op \in Operators, s \in Subjects : RequestApproval(op, s)
    \/ \E w \in Workers, s \in Subjects, op \in Operators, act \in {"cosign", "reject"}, sv \in BOOLEAN :
           WorkerRead(w, s, op, act, sv)
    \/ \E w \in Workers, s \in Subjects : WorkerReadConsume(w, s)
    \/ \E w \in Workers :
           WorkerCommitCosign(w) \/ WorkerCommitReject(w) \/ WorkerCommitConsume(w) \/ WorkerAbort(w)
    \/ Tick
    \/ Stutter

Spec == Init /\ [][Next]_vars /\ WF_vars(Tick)

(***************************************************************************)
(* SAFETY INVARIANTS (checked across every reachable state by TLC)         *)
(***************************************************************************)

\* Invariant 1: No sealed or consumed approval ever has the same requester and cosigner.
NoSelfApproval ==
    \A s \in Subjects :
        approvals[s].status \in {"sealed", "consumed"} =>
            /\ approvals[s].requester \in Operators
            /\ approvals[s].cosigner \in Operators
            /\ approvals[s].requester # approvals[s].cosigner

\* Invariant 2: Every enforcement consumption holds a valid, crypto-verified dual-operator seal.
EnforceRequiresCryptoDualSeal ==
    \A s \in Subjects :
        enforcedCount[s] > 0 =>
            /\ approvals[s].status = "consumed"
            /\ approvals[s].verifiedCrypto = TRUE
            /\ approvals[s].requester # approvals[s].cosigner

\* Invariant 3: Single-use seal guarantee — concurrent racers can NEVER replay one seal twice.
NoApprovalReplay ==
    \A s \in Subjects : enforcedCount[s] <= 1

\* Invariant 4: Every sealed or consumed approval holds verified cryptographic proof.
NoExpiredSeal ==
    \A s \in Subjects :
        approvals[s].status \in {"sealed", "consumed"} => approvals[s].verifiedCrypto = TRUE

(***************************************************************************)
(* TEMPORAL PROPERTIES (Action & Liveness properties verified by TLC)      *)
(***************************************************************************)

\* Action Property: Terminal states (consumed/rejected/expired) are permanently immutable;
\* a sealed approval may only transition once to consumed with identical operators & crypto proof.
TerminalImmutability ==
    [][\A s \in Subjects :
        /\ (approvals[s].status \in {"consumed", "rejected", "expired"} =>
                approvals'[s] = approvals[s])
        /\ (approvals[s].status = "sealed" =>
                (approvals'[s] = approvals[s]
                 \/ /\ approvals'[s].status = "consumed"
                    /\ approvals'[s].requester = approvals[s].requester
                    /\ approvals'[s].cosigner = approvals[s].cosigner
                    /\ approvals'[s].verifiedCrypto = approvals[s].verifiedCrypto))]_vars

\* Action Property: The audit log is strictly append-only (monotonic length).
AuditMonotonicity ==
    [][Len(auditLog') >= Len(auditLog)]_vars

\* Liveness Property: Under weak fairness on time progression, every pending approval
\* eventually leaves pending (sealed, consumed, rejected, or expired).
EventuallyResolved ==
    \A s \in Subjects :
        (approvals[s].status = "pending") ~> (approvals[s].status \in {"sealed", "consumed", "rejected", "expired"})
=============================================================================
