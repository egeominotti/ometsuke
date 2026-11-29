# Formal Verification with TLA+ and TLC

This directory holds formal [TLA+](https://lamport.azurewebsites.net/tla/tla.html) specifications for Ometsuke's security-critical concurrent and distributed protocols, exhaustively model-checked with the **TLC** explicit-state model checker (`tla2tools.jar` v1.7.4 / TLC 2.19).

## Specifications

| Specification | Maps to Implementation | Key Safety & Temporal Properties Checked |
|---|---|---|
| [`FourEyesSeal.tla`](FourEyesSeal.tla) | `internal/domain/seal/foureyes.go`, `internal/adapter/sqlite/seals.go` | `NoSelfApproval`, `EnforceRequiresCryptoDualSeal`, `NoExpiredSeal`, `TerminalImmutability` (atomic SQLite CAS prevents TOCTOU overwrite), `AuditMonotonicity`, liveness `EventuallyResolved` |
| [`ZeroAutoEnforce.tla`](ZeroAutoEnforce.tla) | `internal/app/fleet/rollout.go`, `internal/domain/decision/` | `ZeroAutoEnforceInvariant` under adversarial AI/MCP agents & out-of-order/duplicated fleet sync, `DesiredEnforceRequiresHumanSeal`, `MonotonicPolicyRevision` |
| [`PQFleetEnrollment.tla`](PQFleetEnrollment.tla) | `internal/adapter/sqlite/fleet_pq.go`, `internal/app/fleet/` | `SingleUseTokenEnforcement`, `NoAttackerHijack` under leaked-token replay, `RevokedNodeExcluded`, `NonceReplayIntegrity` |
| [`AuditHashChain.tla`](AuditHashChain.tla) | `internal/domain/audit/`, `internal/adapter/httpapi/compliance_gitops.go` | `UntamperedChainAlwaysValid`, `TamperAlwaysDetected` (zero silent corruption), `WORMNeverCertifiesTamperedChain` |

## Real Concurrency Bugs Caught During Formalization

Writing `FourEyesSeal.tla` and `PQFleetEnrollment.tla` caught two subtle TOCTOU database write gaps before production exposure:

1. `UpdateFourEyesApproval` in `internal/adapter/sqlite/seals.go` originally updated `WHERE id = ?` without guarding `AND status = 'pending_second_seal'`. TLC produced a 6-state counterexample violating `TerminalImmutability` under a concurrent `Cosign` / `Reject` race. Hardened with atomic SQLite CAS returning `errs.ErrConflict` (`HTTP 409`).
2. `ConsumeEnrollmentAndStoreCred` in `internal/adapter/sqlite/fleet_pq.go` now enforces `WHERE id = ? AND uses_count < max_uses AND revoked_at IS NULL AND expires_at > ?` with `RowsAffected() == 1` as defense-in-depth for `SingleUseTokenEnforcement`.

## Run TLC Locally

```sh
./specs/tla/verify.sh
```

The script verifies the SHA-256 digest of official `tla2tools.jar` v1.7.4 (`936a2620...`) and runs TLC via local Java 21+ or Docker `eclipse-temurin:21-jre-alpine`.
