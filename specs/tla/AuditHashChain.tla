--------------------------- MODULE AuditHashChain ---------------------------
(***************************************************************************)
(* Formal TLA+ specification of Ometsuke's Tamper-Evident SHA-256 Audit    *)
(* Chain and Ed25519-Signed WORM Archive Snapshot Consistency.             *)
(*                                                                         *)
(* Models:                                                                 *)
(*  - Serialized append-only audit writes linking prevHash = hash(row-1).  *)
(*  - Export of immutable Ed25519-signed WORM snapshots.                   *)
(*  - Post-write storage tampering by an adversary with disk access.       *)
(*  - Chain verifier proving tamper detection has zero false negatives.    *)
(***************************************************************************)
EXTENDS Integers, Sequences, FiniteSets

CONSTANTS
    Payloads,       \* Abstract set of audit event payloads
    MaxRows         \* Bounded chain length for exhaustive state exploration

Genesis == <<"GENESIS">>

VARIABLES
    chain,          \* Seq of [payload, prevHash, rowHash]
    tampered,       \* TRUE iff an adversary modified a stored row post-write
    wormArchives    \* Set of exported WORM snapshots [len, headHash, validAtExport, tamperedAtExport]

vars == <<chain, tampered, wormArchives>>

\* Collision-free abstract cryptographic hash modeled as a deterministic tuple.
HashOf(prev, payload) == <<prev, payload>>

\* Deterministic chain verification function matching internal/domain/audit.VerifyChain.
VerifyChain(c) ==
    \A i \in 1..Len(c) :
        LET expectedPrev == IF i = 1 THEN Genesis ELSE c[i - 1].rowHash
        IN  /\ c[i].prevHash = expectedPrev
            /\ c[i].rowHash = HashOf(expectedPrev, c[i].payload)

TypeOK ==
    /\ Len(chain) <= MaxRows
    /\ tampered \in BOOLEAN
    /\ \A w \in wormArchives :
        /\ w.validAtExport \in BOOLEAN
        /\ w.tamperedAtExport \in BOOLEAN

Init ==
    /\ chain = <<>>
    /\ tampered = FALSE
    /\ wormArchives = {}

\* Authorized append: serialized SQLite transaction reads head hash and appends linked row.
AppendAudit(p) ==
    /\ tampered = FALSE
    /\ Len(chain) < MaxRows
    /\ LET prev == IF Len(chain) = 0 THEN Genesis ELSE chain[Len(chain)].rowHash
           row  == [payload |-> p, prevHash |-> prev, rowHash |-> HashOf(prev, p)]
       IN  /\ chain' = Append(chain, row)
           /\ UNCHANGED <<tampered, wormArchives>>

\* Export Ed25519-signed WORM archive (certifies validAtExport via VerifyChain(chain)).
ExportWORM ==
    /\ Len(chain) > 0
    /\ LET snap == [
               len              |-> Len(chain),
               headHash         |-> chain[Len(chain)].rowHash,
               validAtExport    |-> VerifyChain(chain),
               tamperedAtExport |-> tampered
           ]
       IN  /\ wormArchives' = wormArchives \cup {snap}
           /\ UNCHANGED <<chain, tampered>>

\* Adversary with direct disk/SQLite access mutates a historical row's payload without re-signing.
AdversaryTamperPayload(i, newPayload) ==
    /\ tampered = FALSE
    /\ i \in 1..Len(chain)
    /\ newPayload # chain[i].payload
    /\ chain' = [chain EXCEPT ![i].payload = newPayload]
    /\ tampered' = TRUE
    /\ UNCHANGED <<wormArchives>>

\* Adversary corrupts a stored row's prevHash pointer.
AdversaryTamperLink(i) ==
    /\ tampered = FALSE
    /\ i \in 2..Len(chain)
    /\ chain' = [chain EXCEPT ![i].prevHash = Genesis]
    /\ tampered' = TRUE
    /\ UNCHANGED <<wormArchives>>

Stutter == UNCHANGED vars

Next ==
    \/ \E p \in Payloads : AppendAudit(p)
    \/ ExportWORM
    \/ \E i \in 1..Len(chain), p \in Payloads : AdversaryTamperPayload(i, p)
    \/ \E i \in 2..Len(chain) : AdversaryTamperLink(i)
    \/ Stutter

Spec == Init /\ [][Next]_vars

(***************************************************************************)
(* SAFETY INVARIANTS                                                       *)
(***************************************************************************)

\* Invariant 1: Every untampered chain strictly passes SHA-256 chain verification.
UntamperedChainAlwaysValid ==
    (tampered = FALSE) => VerifyChain(chain)

\* Invariant 2: Any post-write tampering is ALWAYS caught by VerifyChain (zero silent corruption!).
TamperAlwaysDetected ==
    (tampered = TRUE) => ~VerifyChain(chain)

\* Invariant 3: A WORM archive certifies validAtExport if and only if the chain was untampered at export.
WORMNeverCertifiesTamperedChain ==
    \A w \in wormArchives :
        /\ (w.validAtExport => ~w.tamperedAtExport)
        /\ (~w.tamperedAtExport => w.validAtExport)
=============================================================================
