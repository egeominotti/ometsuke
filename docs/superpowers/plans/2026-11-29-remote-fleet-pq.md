# Infinite Multi-Node Fleet (Post-Quantum Zero-Trust & Isometric View) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Enable Ometsuke to enroll, authenticate, inspect, and govern unlimited remote Linux nodes using Go 1.27 hybrid Post-Quantum cryptography (`TLS 1.3 X25519MLKEM768`, composite `ML-DSA-65 + Ed25519` signatures, `HPKE MLKEM768X25519`), outbound-only Reverse Live RPC, 1-click / ephemeral-SSH onboarding, and an Isometric Fleet View.

**Architecture:** A pure domain `pqc` package provides composite signing and HPKE sealing using only Go 1.27 stdlib. SQLite migration `0027` adds enrollment tokens, active/revoked node credentials, cursor-paginated node indexes, cluster policies, and `node_id` scoping for processes, containers, and DFIR/hardening snapshots. Agents maintain outbound PQ-signed HTTP long-poll RPC channels so hub HTTP and MCP endpoints transparently proxy `?node=<id>` reads without opening inbound ports on managed hosts.

**Tech Stack:** Go 1.27 (`crypto/mldsa`, `crypto/mlkem`, `crypto/hpke`, `crypto/ed25519`, `crypto/tls`, `crypto/sha3`), SQLite WAL (`modernc.org/sqlite`), React 19 + TypeScript 6 + TanStack Virtual + Bun 1.4.4.

**Spec:** [2026-11-29-remote-fleet-design.md](../specs/2026-11-29-remote-fleet-design.md)

## Global Constraints
- Clean inward architecture (`domain` → `app` → `adapter` → `bootstrap`), verified by `internal/archtest`; **every hand-written file ≤ 300 lines**.
- Zero new third-party Go modules; all Post-Quantum crypto uses Go 1.27 standard library (`crypto/mldsa`, `crypto/mlkem`, `crypto/hpke`, `crypto/tls`, `crypto/sha3`).
- Zero automatic enforcement; remote actions disabled by default (`-allow-remote-actions=false`) and double-gated by hub human seal + verified hub PQ signature.
- Strict CSP (`modal={false}`, zero inline styles/scripts), `printable()` for all node/event text, and **195/195 visual identity checks** preserved unchanged (`Topbar.tsx` byte-identical at rest).
- All tests and live scenarios verified via `go test -race ./...`, `web/` lint/check/test/visual/e2e, and real Linux 6.12 + Tetragon v1.8.0 on Proxmox VM 140 (`ometsuke-lab`).

## Review Focus
1. **Cross-context or replayed ML-DSA-65 signatures:** An attacker captures a valid `heartbeat` envelope and replays it to `rpc/reply` or repeats it 2s later — must fail via FIPS 204 `mldsa.Options{Context}` mismatch and 128-bit nonce cache rejection.
2. **Duplicate `node_id` takeover on multi-use token:** A compromised VM holding a `max_uses=0` enrollment token submits an existing active `node_id` — hub must reject with `409 Conflict` without touching active credentials.
3. **Revoked node mid-tunnel:** Admin runs `DELETE /api/v1/nodes/{id}` while a long-poll RPC connection is open — hub immediately closes that node's broker channel and rejects subsequent calls with `401`, while preserving historical ledger `entries`.
4. **OpenSSH flag/shell injection in ephemeral SSH push:** Host entry like `-oProxyCommand=id` or `user@host;id` — parser must reject leading `-`, shell metacharacters, and invalid ports before spawning `ssh`, and wipe temp key file even on context cancellation.
5. **100+ concurrent agents & offline tunnel timeout:** Hub calls `?node=offline-09` or 100 agents poll concurrently under `-race` — offline calls return `503` cleanly without leaking goroutines; 100 concurrent agents complete RPC round-trips race-free.

---

### Task 1: Post-Quantum Hybrid Cryptography Core (`internal/domain/pqc`)
**Files:**
- Create: `internal/domain/pqc/identity.go`, `internal/domain/pqc/envelope.go`, `internal/domain/pqc/pqc_test.go`

**Interfaces:**
- Produces:
  - `const SuiteCompositeV1 = "composite-ed25519-mldsa65-v1"`, `const MaxClockSkew = 30 * time.Second`
  - `type Identity struct` (`GenerateIdentity() (*Identity, error)`, `IdentityFromSeeds(edSeed, mlSeed, hpkePQSeed, hpkeX25519Seed []byte) (*Identity, error)`, `Public() PublicIdentity`, `Seeds() IdentitySeeds`)
  - `type PublicIdentity struct { Ed25519, MLDSA65, HPKE string }` (base64url raw encodings)
  - `type SignedEnvelope struct { Suite, NodeID string; Timestamp int64; Nonce, BodySHA3, SigEd25519, SigMLDSA65 string; Payload []byte }`
  - `SignEnvelope(id *Identity, nodeID, ctxLabel string, payload []byte, now time.Time) (SignedEnvelope, error)`
  - `VerifyEnvelope(pub PublicIdentity, ctxLabel string, env SignedEnvelope, now time.Time, nonces *NonceCache) error`
  - `SealHPKE(recipientHPKEPub string, info, plaintext []byte) (string, error)` / `OpenHPKE(id *Identity, info []byte, sealedB64 string) ([]byte, error)`
  - `NewNonceCache(ttl time.Duration, maxEntries int) *NonceCache` (`SeenOrAdd(nonce string, now time.Time) bool`)

- [ ] **Step 1: Write failing tests in `internal/domain/pqc/pqc_test.go`** covering `GenerateIdentity` → `Seeds` → `IdentityFromSeeds` round-trip, `SignEnvelope`/`VerifyEnvelope` pass, tamper on payload/Ed25519/ML-DSA-65, wrong `ctxLabel` (Review Focus #1), clock skew > 30s, duplicate nonce replay (Review Focus #1), and `SealHPKE`/`OpenHPKE` with wrong key or wrong `info`.
- [ ] **Step 2: Run `go test -race ./internal/domain/pqc/...`** — verify compile/test FAIL.
- [ ] **Step 3: Implement `identity.go` and `envelope.go`** using `crypto/mldsa` (`MLDSA65()`, `Options{Context: ctxLabel}`), `crypto/ed25519`, `crypto/mlkem` (`GenerateKey768`), `crypto/ecdh` (`X25519`), `crypto/hpke` (`MLKEM768X25519()`, `HKDFSHA256()`, `AES256GCM()`), and `crypto/sha3.Sum256`.
- [ ] **Step 4: Run `go test -race -count=1 ./internal/domain/pqc/...`** — verify PASS.
- [ ] **Step 5: Commit** `feat(pqc): add Go 1.27 hybrid ML-DSA-65 + Ed25519 and HPKE MLKEM768X25519 core`.

---

### Task 2: Fleet Domain Models & SQLite Migration `0027` (`internal/domain/fleet`, `internal/adapter/sqlite`)
**Files:**
- Modify: `internal/domain/fleet/node.go`, `internal/domain/audit/record.go`, `internal/app/audits/words.go`
- Create: `internal/domain/fleet/enrollment.go`, `internal/domain/fleet/rpc.go`, `internal/adapter/sqlite/migrations/0027_fleet_pq_scale.sql`, `internal/adapter/sqlite/fleet_pq.go`, `internal/adapter/sqlite/fleet_pq_test.go`
- Modify: `internal/adapter/sqlite/fleet.go`, `internal/adapter/sqlite/forensics_history.go`, `internal/adapter/sqlite/ledger.go`

**Interfaces:**
- Consumes: `pqc.PublicIdentity`
- Produces:
  - `fleet.EnrollmentToken`, `fleet.NodeCredential`, `fleet.NodeQuery` (`Q, Cluster, Status, Cursor string; Limit int`), `fleet.NodePage` (`Nodes []Node; NextCursor string; Summary FleetSummary`), `fleet.RPCRequest`, `fleet.RPCReply`, `fleet.ContainerMeta`
  - `audit.ActFleetEnroll`, `audit.ActFleetRevoke`, `audit.ActFleetToken`, `audit.ActFleetSSHDeploy`, `audit.ActFleetRemoteAction`
  - `sqlite.Store`: `CreateEnrollmentToken`, `ListEnrollmentTokens`, `RevokeEnrollmentToken`, `ConsumeEnrollmentAndStoreCred` (atomic tx returning `errs.ErrConflict` if active `node_id` exists), `LookupActiveCredByNode`, `RotateNodeCred`, `RevokeAndDeleteNode`, `QueryNodesPage`, `ListDesiredPoliciesForNode` (matches `node_id=''`, `cluster=?`, or `node_id=?`), node-scoped `SaveDFIRSnapshotForNode` / `ListDFIRSnapshotsForNode` / `LatestDFIRSnapshotForNode`.

- [ ] **Step 1: Write failing tests in `internal/adapter/sqlite/fleet_pq_test.go`** covering migration `0027`, unlimited (`max_uses=0`) vs bounded token consumption, expired/revoked token refusal, duplicate active `node_id` returning `errs.ErrConflict` (Review Focus #2), `RevokeAndDeleteNode` tombstone + preserving historical `entries` + clean re-enroll (Review Focus #3), cursor pagination across 120 nodes, and cluster-scoped policy inheritance.
- [ ] **Step 2: Run `go test -race ./internal/adapter/sqlite/... -run TestFleetPQ`** — verify FAIL.
- [ ] **Step 3: Add domain structs, audit actions, `0027_fleet_pq_scale.sql`, and SQLite methods** (splitting files to stay ≤ 300 lines each).
- [ ] **Step 4: Run `go test -race -count=1 ./internal/domain/... ./internal/adapter/sqlite/... -run 'TestFleet|TestMigration'`** — verify PASS.
- [ ] **Step 5: Commit** `feat(fleet): add migration 0027 for PQ credentials, infinite-node pagination and scoping`.

---

### Task 3: Fleet Application Services, Rate Limiter & Reverse Live RPC Broker (`internal/app/fleet`)
**Files:**
- Create: `internal/app/fleet/enroll.go`, `internal/app/fleet/broker.go`, `internal/app/fleet/ratelimit.go`, `internal/app/fleet/broker_test.go`
- Modify: `internal/app/fleet/service.go`

**Interfaces:**
- Consumes: `pqc.Identity`, `pqc.SignedEnvelope`, `pqc.SealHPKE`, `pqc.OpenHPKE`, Task 2 store interfaces
- Produces:
  - `fleet.HubSecurity`: holds hub `pqc.Identity`, `NonceCache`, `EnrollLimiter` (10/min/IP), `IngestLimiter` (per-node token bucket); methods `CreateEnrollmentToken`, `EnrollNode` (returns HPKE-sealed credentials), `VerifyAgentEnvelope`, `RotateNode`, `RevokeNode`.
  - `fleet.Broker`: `Poll(ctx, nodeID) (*RPCRequest, error)`, `DeliverReply(reply RPCReply) bool`, `Call(ctx, nodeID, method string, params []byte) (RPCReply, error)`, `CloseNode(nodeID)`, `OnlineTunnels() map[NodeID]bool`.

- [ ] **Step 1: Write failing tests in `internal/app/fleet/broker_test.go`** covering 100 concurrent simulated PQ agents polling and replying under `-race` (Review Focus #5), offline node returning `errs.ErrUnavailable`, `CloseNode` cancelling an in-flight poll on revocation (Review Focus #3), and per-IP/per-node rate limiting.
- [ ] **Step 2: Run `go test -race ./internal/app/fleet/...`** — verify FAIL.
- [ ] **Step 3: Implement `enroll.go`, `broker.go`, `ratelimit.go`, and extend `service.go`**.
- [ ] **Step 4: Run `go test -race -count=1 ./internal/app/fleet/...`** — verify PASS.
- [ ] **Step 5: Commit** `feat(fleet): add PQ enrollment service, rate limiter and 100-node reverse RPC broker`.

---

### Task 4: Hub PQ HTTP Transport, `install.sh` / Binary Distribution & Ephemeral SSH Push (`internal/adapter/fleethttp`, `internal/adapter/sshdeploy`, `internal/adapter/httpapi`)
**Files:**
- Create: `internal/adapter/fleethttp/enroll.go`, `internal/adapter/fleethttp/installer.go`, `internal/adapter/fleethttp/rpc.go`, `internal/adapter/fleethttp/pq_test.go`
- Create: `internal/adapter/sshdeploy/runner.go`, `internal/adapter/sshdeploy/runner_test.go`
- Modify: `internal/adapter/fleethttp/handler.go`, `internal/adapter/httpapi/auth.go`, `internal/adapter/httpapi/enterprise_forensics.go`, `internal/bootstrap/config_enterprise.go`, `internal/bootstrap/wire_fleet.go`

**Interfaces:**
- Consumes: Task 3 `fleet.HubSecurity`, `fleet.Broker`
- Produces:
  - Agent PQ endpoints under `/api/v1/fleet/`: `POST /enroll`, `GET /install.sh?token=...`, `GET /binary?arch=amd64|arm64` (with `X-Ometsuke-SHA256`), `POST /heartbeat`, `POST /ingest` (max 500 entries), `POST /forensics`, `POST /policies/sync`, `POST /rpc/poll`, `POST /rpc/reply`, `POST /rotate` (recording `r.TLS.CurveID` as `tls_kex`).
  - Operator admin endpoints under `/api/v1/nodes/`: `GET /nodes` (paginated + `summary` + `tunnel_live` + `pq_suite` + `tls_kex`), `GET/POST/DELETE /nodes/tokens`, `GET/POST /nodes/ssh-deploy` (gated by `PermAdmin` + opt-in `-allow-ssh-deploy` on non-loopback), `DELETE /nodes/{id}` (`PermAdmin`), `POST /nodes/{id}/actions` (`PermSeal`).
  - `sshdeploy.ValidateTarget(raw string) (Target, error)` rejecting leading `-`, shell metacharacters, invalid ports; `Runner.Start(ctx, req) (jobID string, err error)` using `os/exec` arg arrays + `0600` temp key zeroed & removed in `defer`, max 8 concurrent workers.

- [ ] **Step 1: Write failing tests** in `internal/adapter/sshdeploy/runner_test.go` (option-injection `-oProxyCommand=id`, shell metachars, key file wipe on cancel — Review Focus #4) and `internal/adapter/fleethttp/pq_test.go` (enroll → HPKE open → PQ signed RPC poll/reply → `409` duplicate `node_id` → `DELETE` revokes to `401` → `install.sh` SHA-256 + `setfacl` check + RBAC `viewer`/`operator`/`admin`).
- [ ] **Step 2: Run `go test -race ./internal/adapter/sshdeploy/... ./internal/adapter/fleethttp/...`** — verify FAIL.
- [ ] **Step 3: Implement `sshdeploy`, `fleethttp` PQ endpoints, installer template, RBAC in `httpapi/auth.go` (`GET /api/v1/nodes/tokens` and `GET /api/v1/nodes/ssh-deploy*` → `PermAdmin`), and `-agent-binaries` / `-allow-ssh-deploy` flags**.
- [ ] **Step 4: Run `go test -race -count=1 ./internal/adapter/sshdeploy/... ./internal/adapter/fleethttp/... ./internal/adapter/httpapi/...`** — verify PASS.
- [ ] **Step 5: Commit** `feat(fleethttp): add PQ agent endpoints, self-hosted install.sh and ephemeral SSH push`.

---

### Task 5: Node-Scoped Live Hub Routing, SSE Node Filter, Watchlist Fleet Wiring & 23 MCP Tools (`internal/adapter/httpapi`, `internal/adapter/mcp`, `internal/bootstrap`)
**Files:**
- Create: `internal/adapter/httpapi/remote_proxy.go`, `internal/adapter/httpapi/remote_proxy_test.go`, `internal/adapter/mcp/tools_fleet.go`
- Modify: `internal/adapter/httpapi/server.go`, `internal/adapter/httpapi/kernel_live.go`, `internal/adapter/httpapi/firewall_live.go`, `internal/adapter/httpapi/memory_forensics.go`, `internal/adapter/httpapi/forensics.go`, `internal/adapter/httpapi/forensics_ioc.go`, `internal/adapter/httpapi/enterprise_forensics.go`, `internal/adapter/httpapi/hardening.go`, `internal/adapter/httpapi/stream.go`, `internal/adapter/mcp/protocol/tools.go`, `internal/adapter/mcp/tools_forensics.go`, `internal/adapter/mcp/tools_enterprise.go`, `internal/adapter/mcp/server.go`, `internal/adapter/mcp/server_test.go`, `internal/bootstrap/serve.go`, `internal/bootstrap/wire_fleet.go`, `e2e/mcp_test.go`

**Interfaces:**
- Consumes: `fleet.Broker` via narrow `httpapi.FleetRPC` & `mcp.FleetRPC` interfaces (preserving inward/no-cross-adapter archtest rule).
- Produces:
  - `?node=<id>` live RPC proxying on `/kernel/live`, `/firewall/live`, `/memory/processes`, `/memory/processes/{pid}`, `/forensics/{sweep,ioc-scan,fim,dns,history,diff,snapshot,bundle}`, `/hardening/posture`, `/policies`, and server-side `?node=` on `/api/v1/stream`.
  - `fleetEntrySink` populates `processes`/`containers` and publishes via `watchedPub` (live IOC watchlist hits on remote nodes).
  - MCP tool `fleet_nodes` + optional `node_id` on 8 DFIR/observatory MCP tools (**23 MCP tools: 21 read-only + 2 proposal**).

- [ ] **Step 1: Write failing tests** in `internal/adapter/httpapi/remote_proxy_test.go` (proxied `?node=worker-01` vs local default vs offline `503` — Review Focus #5; SSE `?node=` filtering) and update `internal/adapter/mcp/server_test.go` for 23 tools + `fleet_nodes`.
- [ ] **Step 2: Run `go test -race ./internal/adapter/httpapi/... ./internal/adapter/mcp/...`** — verify FAIL.
- [ ] **Step 3: Implement remote proxy dispatch, SSE node filter, `watchedPub` fleet wiring, hub `pqc.Identity` persistence (`<data>/fleet-hub.key` `0600`), and MCP tool updates**.
- [ ] **Step 4: Run `go test -race -count=1 ./internal/adapter/httpapi/... ./internal/adapter/mcp/... ./internal/archtest/...`** — verify PASS.
- [ ] **Step 5: Commit** `feat(httpapi,mcp): route live ?node= inspection via PQ broker and add fleet_nodes MCP tool`.

---

### Task 6: Post-Quantum Agent Runtime, `enroll` Subcommand & Opt-In Remote Actions (`internal/adapter/fleetagent`, `internal/bootstrap/agent.go`, `cmd/ometsuke/agent.go`)
**Files:**
- Create: `internal/adapter/fleetagent/pq_client.go`, `internal/adapter/fleetagent/pq_client_test.go`, `internal/bootstrap/agent_rpc.go`
- Modify: `internal/adapter/fleetagent/agent.go`, `internal/bootstrap/agent.go`, `cmd/ometsuke/agent.go`

**Interfaces:**
- Consumes: `pqc.Identity`, `pqc.SignEnvelope`, `pqc.VerifyEnvelope`, `pqc.SealHPKE`, `pqc.OpenHPKE`, `hostinfo.*`, `response.Executor`, `cri.Detect`
- Produces:
  - CLI `ometsuke agent enroll -hub <url> -token <tok> [-node-id ...] [-cluster ...] [-credentials <path>] [-hub-ca <pem>] [-insecure-allow-http]`
  - CLI `ometsuke agent -credentials <path> [-tetragon ...] [-docker ...] [-cri ...] [-allow-remote-actions=false]`
  - Concurrent agent loops: PQ-signed event batch forwarder (with local Docker container metadata), heartbeat, 10m DFIR+hardening push, monitor-first + verified-watch policy reconciler, persistent outbound PQ+HPKE RPC worker, and 12h automatic key rotation (`POST /api/v1/fleet/rotate`).

- [ ] **Step 1: Write failing tests in `internal/adapter/fleetagent/pq_client_test.go`** verifying HTTPS enforcement for non-loopback hubs, TLS 1.3 `X25519MLKEM768` handshake, `Enroll` HPKE credential decryption, tampered hub RPC signature rejection, and refusal of `execute_action` when `AllowRemoteActions == false`.
- [ ] **Step 2: Run `go test -race ./internal/adapter/fleetagent/...`** — verify FAIL.
- [ ] **Step 3: Implement `pq_client.go`, `agent_rpc.go`, and update `agent.go` / `cmd/ometsuke/agent.go`**.
- [ ] **Step 4: Run `go test -race -count=1 ./internal/adapter/fleetagent/... ./cmd/ometsuke/... ./internal/archtest/...`** — verify PASS.
- [ ] **Step 5: Commit** `feat(agent): add PQ enrollment, TLS 1.3 hybrid transport, reverse RPC worker and key rotation`.

---

### Task 7: Console UI — Remote Scope, Add Node Wizard & Isometric 3D Fleet Map (`web/`)
**Files:**
- Create: `web/src/app/scope/NodeScopeContext.tsx`, `web/src/api/fleetAdmin.ts`, `web/src/features/nodes/IsometricFleetMap.tsx`, `web/src/features/nodes/AddNodePanel.tsx`, `web/src/features/nodes/nodes_scale.test.tsx`
- Modify: `web/src/app/shell/Shell.tsx`, `web/src/app/shell/Topbar.tsx`, `web/src/app/routes.tsx`, `web/src/features/nodes/NodesPage.tsx`, `web/src/features/kernel/KernelLivePage.tsx`, `web/src/features/egress/FirewallLivePage.tsx`, `web/src/features/memory/MemoryForensicsPage.tsx`, `web/src/features/forensics/ForensicsPage.tsx`, `web/src/features/policies/KernelHardeningPage.tsx`, `web/src/features/events/EventsPage.tsx`

**Interfaces:**
- Consumes: Task 4 & Task 5 `/api/v1/nodes/*` and `?node=` query contracts.
- Produces:
  - `useNodeScope()` (`nodeId`, `setNodeId`, `clearNodeId`) + subtle scope banner in `Shell.tsx` (with hub-wide warning on non-scoped routes) while keeping `Topbar.tsx` byte-identical at rest (195/195 visual pass!).
  - Day-0 `/` bypass of `/first-run` when fleet nodes or tokens exist.
  - `/nodes` with toggleable **Isometric 3D SVG Fleet Map** (flat-ink isometric server blocks per cluster showing online/degraded/offline, DFIR risk, `PQ-HYBRID` & `TUNNEL` state) + `@tanstack/react-virtual` infinite-node paginated table + **Add node** wizard (Tab 1: 1-click PQ installer + tokens; Tab 2: ephemeral SSH push with live job status).

- [ ] **Step 1: Write failing Vitest tests in `web/src/features/nodes/nodes_scale.test.tsx`** covering 150-node paginated/virtualized rendering, Isometric map toggle & click-to-inspect, Add Node token generation & copyable `curl | sudo sh`, and zero extra Topbar chrome at rest.
- [ ] **Step 2: Run `cd web && bun run --bun test src/features/nodes/`** — verify FAIL.
- [ ] **Step 3: Implement scope context, Isometric map, Add Node panel, virtualized `/nodes` desk, and `?node=` plumbing (every file ≤ 300 lines); run `cd web && bun run --bun build`**.
- [ ] **Step 4: Run `cd web && bun run --bun lint && bun check && bun run --bun test -- --maxWorkers=4 && bun run --bun visual && bun run --bun e2e`** — verify 100% PASS (195 visual + 170+ E2E + axe).
- [ ] **Step 5: Commit** `feat(web): add isometric fleet map, infinite-node desk, PQ add-node wizard and remote scope`.

---

### Task 8: Real Binary PQ TLS 1.3 E2E, Proxmox VM 140 Live Verification & Docs Sync
**Files:**
- Create: `e2e/fleet_pq_test.go`
- Modify: `README.md`, `SECURITY.md`, `docs/fleet-and-auth.md`, `docs/operations.md`, `docs/forensics.md`, `docs/architecture/adapters.md`, `docs/architecture/runtime.md`, `docs/architecture/quality.md`, `site/scripts/gen-api.ts`, `site/scripts/generate.test.ts`, `site/scripts/prerender.ts`, `site/src/pages/homeData.ts`, `site/src/components/SearchModal.tsx`

- [ ] **Step 1: Write real binary E2E `e2e/fleet_pq_test.go`** booting hub with self-signed TLS 1.3 + `-auth-mode=bearer`, creating enrollment token, running real `ometsuke agent enroll` + `ometsuke agent`, asserting negotiated `X25519MLKEM768`, live remote `kernel_live`/`forensics_sweep`/`forensics_fim`/`hardening_posture` via `?node=`, `rotate`, and instant `DELETE` revocation (`401`).
- [ ] **Step 2: Run full CI checks** (`gofmt`, `go fix -diff`, `go vet`, `go test -race -count=1 ./...`, `internal/archtest`, `site/` generate/test/typecheck/build, 3-target cross-builds).
- [ ] **Step 3: Live verification on Proxmox VM 140 (`ometsuke-lab`, Linux 6.12 + Tetragon v1.8.0):** deploy hub + run real `install.sh` / `ometsuke agent enroll` against local/loopback or container node, verify live `PQ-HYBRID` tunnel, Isometric Fleet Map, live remote `/kernel-live`, `/memory`, `/forensics`, and 23 MCP tools.
- [ ] **Step 4: Update docs & `site/` (23 MCP tools: 21 read-only + 2 proposal), verify clean rebuild & push**.
