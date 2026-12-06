# Formal Verification with TLA+ and TLC

This directory holds **6 formal [TLA+](https://lamport.azurewebsites.net/tla/tla.html) specifications** covering Ometsuke's security-critical concurrent and distributed protocols, exhaustively model-checked with **TLC 2.19** (`tla2tools.jar` v1.7.4, **1,936,802 states generated · 280,622 distinct states · 0 errors**).

## Specifications

| Specification | Maps to Implementation | States (Generated / Distinct) | Key Safety & Temporal Properties Checked |
|---|---|---:|---|
| [`FourEyesSeal.tla`](FourEyesSeal.tla) | `internal/domain/seal/foureyes.go`, `internal/adapter/sqlite/seals.go` | `34,922` / `8,446` | `NoSelfApproval`, `EnforceRequiresCryptoDualSeal`, `NoExpiredSeal`, `TerminalImmutability`, `AuditMonotonicity`, liveness `EventuallyResolved` |
| [`ZeroAutoEnforce.tla`](ZeroAutoEnforce.tla) | `internal/app/fleet/rollout.go`, `internal/domain/decision/` | `1,367,937` / `161,904` | `ZeroAutoEnforceInvariant` under adversarial AI/MCP agents & out-of-order/duplicated fleet sync, `DesiredEnforceRequiresHumanSeal`, `MonotonicPolicyRevision` |
| [`PQFleetEnrollment.tla`](PQFleetEnrollment.tla) | `internal/adapter/sqlite/fleet_pq.go`, `internal/app/fleet/` | `299,130` / `53,363` | `SingleUseTokenEnforcement`, `NoAttackerHijack`, `RevokedNodeExcluded`, `NonceReplayIntegrity` |
| [`AuditHashChain.tla`](AuditHashChain.tla) | `internal/domain/audit/`, `internal/adapter/httpapi/compliance_gitops.go` | `84,767` / `33,907` | `UntamperedChainAlwaysValid`, `TamperAlwaysDetected` (zero silent corruption), `WORMNeverCertifiesTamperedChain` |
| [`ReverseRPCBroker.tla`](ReverseRPCBroker.tla) | `internal/app/fleet/broker.go`, `internal/adapter/fleethttp/rpc.go` | `5,005` / `1,098` | `NoCrossNodeDelivery`, `SingleReplyPerCall`, `RevokedNodeNeverActive`, `CallResultImmutable`, liveness `EveryCallEventuallyTerminates` |
| [`PQKeyRotation.tla`](PQKeyRotation.tla) | `internal/adapter/sqlite/fleet_pq.go`, `internal/app/fleet/` | `145,041` / `21,904` | `OnlyActiveKeyAccepted`, `RevokedHasNoActiveKey`, `RotatedCompromisedKeyRejected`, `RevocationPermanent`, `MonotonicRotation` |

## Real Bugs Discovered & Fixed via TLC Counterexamples

1. **Four-Eyes TOCTOU overwrite (`TerminalImmutability`):** `UpdateFourEyesApproval` in `internal/adapter/sqlite/seals.go` originally updated `WHERE id = ?` without `AND status = 'pending_second_seal'`. TLC produced a minimal counterexample showing a concurrent `Reject` overwriting an already-`sealed` approval. Hardened with atomic SQLite CAS (`errs.ErrConflict` -> HTTP `409`).
2. **Single-use PQ enrollment token conditional guard (`SingleUseTokenEnforcement`):** `ConsumeEnrollmentAndStoreCred` in `internal/adapter/sqlite/fleet_pq.go` now enforces `WHERE id = ? AND (max_uses = 0 OR uses_count < max_uses) AND revoked_at IS NULL AND expires_at > ?` with `RowsAffected() == 1`.
3. **Cross-node Reverse RPC reply spoofing (`NoCrossNodeDelivery`):** `Broker.DeliverReply` in `internal/app/fleet/broker.go` originally keyed pending calls solely by `RequestID` without verifying `pending.nodeID == reply.NodeID`. TLC produced a 4-state counterexample showing a compromised peer node spoofing another node's RPC reply. Hardened to bind `pendingCall.nodeID` and verify sender identity on every delivery.

## Run TLC Locally

```sh
./specs/tla/verify.sh
```

The script verifies the SHA-256 digest of official `tla2tools.jar` v1.7.4 (`936a2620...`) and runs all 6 specs via local Java 21+ or Docker `eclipse-temurin:21-jre-alpine`.
