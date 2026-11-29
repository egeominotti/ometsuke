---
name: formal-verification-tla
description: Use when modifying concurrent state machines, SQLite transitions, Four-Eyes seals, Post-Quantum enrollment or key rotation, Reverse RPC routing, audit chains, or policy enforcement gates, or when running or extending TLA+ / TLC specs in specs/tla/.
---

# Formal Verification with TLA+ and TLC

## Overview

Ometsuke formally verifies its six most critical concurrent and distributed security protocols in `specs/tla/` using the **TLC explicit-state model checker** (`tla2tools.jar v1.7.4` / TLC 2.19). A TLA+ spec is only trustworthy when it faithfully models real concurrency interleavings and catches injected bugs with minimal counterexamples.

## Existing Specifications (`specs/tla/`)

| Spec | Real Go Code Modeled | Core Guarantees |
|---|---|---|
| `FourEyesSeal.tla` | `domain/seal/foureyes.go`, `sqlite/seals.go` | `NoSelfApproval`, `EnforceRequiresCryptoDualSeal`, `TerminalImmutability`, `EventuallyResolved` |
| `ZeroAutoEnforce.tla` | `app/fleet/rollout.go`, `domain/decision/` | `ZeroAutoEnforceInvariant` under adversarial AI/MCP & reordering net, `MonotonicPolicyRevision` |
| `PQFleetEnrollment.tla` | `sqlite/fleet_pq.go`, `app/fleet/` | `SingleUseTokenEnforcement`, `NoAttackerHijack`, `RevokedNodeExcluded`, `NonceReplayIntegrity` |
| `AuditHashChain.tla` | `domain/audit/`, `httpapi/compliance_gitops.go` | `UntamperedChainAlwaysValid`, `TamperAlwaysDetected`, `WORMNeverCertifiesTamperedChain` |
| `ReverseRPCBroker.tla` | `app/fleet/broker.go`, `fleethttp/rpc.go` | `NoCrossNodeDelivery`, `SingleReplyPerCall`, `RevokedNodeNeverActive`, `EveryCallEventuallyTerminates` |
| `PQKeyRotation.tla` | `sqlite/fleet_pq.go`, `app/fleet/` | `OnlyActiveKeyAccepted`, `RevokedHasNoActiveKey`, `RotatedCompromisedKeyRejected`, `RevocationPermanent` |

## Modeling Rules

1. **Model two-phase concurrency explicitly (`Read -> Compute -> Write`).** Never collapse an HTTP handler + SQLite read + SQLite write into one atomic TLA+ action unless the database actually executes it atomically. Splitting read and write phases is how TLC finds real TOCTOU bugs.
2. **Model adversaries explicitly.** Include compromised peers, replayed tokens/nonces, malicious AI/MCP proposals, out-of-order/duplicated network bags, and post-write disk tampering.
3. **Avoid TLC modeling traps:**
   - **Mixed-type equality crash:** keep abstract hash/sentinel values homogeneous (e.g., `Genesis == <<"GENESIS">>` tuple, never integer `0` compared with tuple `<<prev, payload>>`).
   - **Bounded-clock liveness artifacts:** when checking `EventuallyResolved` under `now \in 0..MaxTime` with `WF_vars(Tick)`, guard new request creation with `now + TTL < MaxTime` so expiry is observable within the finite horizon.
4. **Prove every invariant is tight via fault injection.** Temporarily disable one guard in a scratch copy (`/tmp/tla/*.tla`) and verify TLC exits non-zero with a minimal counterexample trace. Delete scratch files afterward.
5. **Pair every formal guard with a Go `-race` regression test.** Update Go code and add a concurrent test proving the exact TLC counterexample cannot occur in production.

## Running TLC

```sh
./specs/tla/verify.sh
```

The runner verifies the pinned SHA-256 of official `tla2tools.jar v1.7.4` and executes TLC via local Java 21+ or Docker `eclipse-temurin:21-jre-alpine` using `-metadir /tmp/tlc-meta` so the git tree stays clean. Every `.tla` and `.cfg` file must remain <= 300 lines.
