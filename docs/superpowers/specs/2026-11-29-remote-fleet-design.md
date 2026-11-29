# Infinite Multi-Node Fleet: Post-Quantum Zero-Trust Enrollment, Live Remote Inspection & Isometric Fleet View

**Date:** 2026-11-29
**Status:** Ready for maintainer approval (post-builder-review)
**Scope:** Ometsuke Hub (`cmd/ometsuke`), Node Agent (`ometsuke agent`), Post-Quantum crypto package (`internal/domain/pqc`), SQLite (`0027`), HTTP/MCP APIs, and embedded Web Console (`web/`). *(Follow-up Project 2: interactive/isometric runnable console playground inside `site/` docs.)*

---

## 1. Intent & Why

The maintainer needs Ometsuke to govern **unlimited Linux servers (100, 1,000, or N nodes)** with a frictionless onboarding experience, state-of-the-art **Post-Quantum Zero-Trust security**, and full remote inspection from a single console:
1. An operator installs the agent on any target host via a single generated command (or optional ephemeral SSH push) and the node appears automatically under **Nodes** within seconds.
2. Every node communicates **outbound-only** (no inbound ports on managed hosts; works behind NAT, firewalls, VPNs, Tailscale, and reverse proxies).
3. Selecting any remote node lets the operator inspect **Kernel live, Firewall live, Memory forensics, DFIR sweep, Baseline drift, Binary FIM, DNS, Hardening posture, Evidence bundles, Events, Process tree, and Policies** live on that server, plus visualize the entire fleet in an **interactive Isometric Fleet Map** alongside a virtualized table.

---

## 2. Goals, Non-Goals & Anti-Goals

### Goals
- **Unlimited node scale:** Server-side paginated/indexed SQLite queries (`GET /api/v1/nodes?q=&cluster=&status=&limit=&cursor=`), aggregate counts (`total/online/degraded/offline/tunnel_live`), unlimited-use enrollment tokens (`max_uses=0`), bounded per-node ingest rate-limiting, and a virtualized table + interactive **Isometric Fleet View** on `/nodes`.
- **Hybrid Post-Quantum Zero-Trust Security (100% Go 1.27 stdlib — zero external crypto deps):**
  - **Transport (TLS 1.3 Hybrid PQ):** `MinVersion: tls.VersionTLS13` with native Go 1.27 `X25519MLKEM768` / `SecP384r1MLKEM1024` (NIST FIPS 203). Hub logs and displays each node's negotiated TLS key-exchange group (`PQ-HYBRID` badge on `/nodes`). Agents require `https://` for non-loopback hubs unless explicitly passed `--insecure-allow-http` for closed lab VPNs, and support custom CA (`--hub-ca`) and optional mTLS.
  - **Bidirectional Composite Tightly-Bound Signatures (`composite-ed25519-mldsa65-v1`):** Both hub and every agent generate independent **FIPS 204 `ML-DSA-65` + `Ed25519`** key pairs (private keys `0600`, never leave host). Both signatures MUST verify (`AND` logic) with FIPS 204 domain separation (`mldsa.Options{Context: "ometsuke-fleet-v1:<dir>:<op>"}`). Signatures travel in a compact JSON `POST` envelope (avoiding HTTP proxy 4 KB header limits caused by 3,309-byte ML-DSA-65 signatures) with strict anti-replay (`±30s` timestamp, 128-bit nonce cache, `SHA3-256` body hash).
  - **End-to-End Post-Quantum Payload Encryption (`crypto/hpke` `MLKEM768X25519` / X-Wing + `HKDF-SHA256` + `AES-256-GCM`):** Enrollment credential delivery (`node_token`) and all Reverse RPC requests/replies are HPKE-sealed end-to-end with `info` bound to `node_id` + `request_id` — unreadable even by TLS-terminating reverse proxies.
  - **Automatic key rotation & instant revocation:** `POST /api/v1/fleet/rotate` rotates `ML-DSA-65 + Ed25519 + MLKEM768X25519` + `node_token` seamlessly without restarts; `DELETE /api/v1/nodes/{id}` revokes credentials immediately, closes the live RPC tunnel, and records a hash-chained audit seal.
- **Zero-friction enrollment & optional ephemeral SSH push:** Copyable 1-click installer (`GET /api/v1/fleet/install.sh?token=...`) with mandatory SHA-256 binary verification (`GET /api/v1/fleet/binary?arch=amd64|arm64`), live non-disruptive Tetragon socket ACL (`setfacl` + systemd drop-in for restarts), non-root `ometsuke-agent` service (`CAP_SYS_PTRACE` + `CAP_DAC_READ_SEARCH`), plus optional ephemeral SSH push (memory-only keys, zero DB persistence, strict anti-option-injection arg validation).
- **Full remote inspection & MCP support:** Outbound reverse live RPC (`POST /api/v1/fleet/rpc/poll` + `POST /api/v1/fleet/rpc/reply`) proxies live reads for any selected `?node=<id>`, including per-node DFIR/hardening baseline diffing, remote process trees, `?node=` SSE filtering, realtime watchlist alerts on remote entries, and optional `node_id` on MCP tools (**23 MCP tools total: 21 read-only + 2 proposal**).

### Non-Goals & Anti-Goals
- **Non-goals:** Persisting SSH keys/passwords in SQLite; automatic enforcement; Windows/macOS managed eBPF agents.
- **Anti-goals:** Opening inbound ports on managed nodes; allowing one compromised node to impersonate another or DoS SQLite; breaking single-host loopback mode or any of the **195 visual identity checks**; executing remote actions without BOTH a hub human seal AND agent opt-in (`-allow-remote-actions=false` by default).

---

## 3. Architecture & Settled Design Calls

### 3.1 Post-Quantum Crypto Core (`internal/domain/pqc/`)
Pure domain package (stdlib only: `crypto/mldsa`, `crypto/mlkem`, `crypto/hpke`, `crypto/ed25519`, `crypto/ecdh`, `crypto/sha3`, `crypto/subtle`, `crypto/rand`):
- `Identity`: holds `Ed25519` + `ML-DSA-65` signing keys and `HPKE MLKEM768X25519` (`mlkem.DecapsulationKey768` + `ecdh.X25519`) encryption keys; serializes private seeds (`0600`) and public bundle (`PublicIdentity`).
- `SignedEnvelope`: `{ suite, node_id, timestamp, nonce, body_sha3, sig_ed25519, sig_mldsa65, payload }` with algorithm agility (`suite: "composite-ed25519-mldsa65-v1"`), verified via `VerifyComposite(pub, context, env, now, nonceCache)`.
- `SealPayload(recipientPub, info, plaintext)` / `OpenPayload(priv, info, sealed)` using `hpke.MLKEM768X25519()` + `hpke.HKDFSHA256()` + `hpke.AES256GCM()`.

### 3.2 Schema & Lifecycle (`internal/adapter/sqlite/migrations/0027_fleet_pq_scale.sql`)
- `fleet_enrollment_tokens`: `id`, `token_hash` (SHA3-256, unique), `label`, `cluster`, `labels_json`, `max_uses` (`0` = unlimited), `uses_count`, `expires_at`, `created_by`, `created_at`, `revoked_at`.
- `fleet_node_credentials`: surrogate `id INTEGER PRIMARY KEY AUTOINCREMENT`, `node_id`, `token_hash` (unique), `pub_ed25519`, `pub_mldsa65`, `pub_hpke`, `crypto_suite`, `tls_kex`, `agent_version`, `allow_remote_actions`, `enrolled_at`, `rotated_at`, `revoked_at`, plus `CREATE UNIQUE INDEX fleet_cred_active_node ON fleet_node_credentials(node_id) WHERE revoked_at IS NULL`.
  - **Collision rule `[Builder call]`:** Enrolling an already-active `node_id` fails with `409 Conflict` (prevents node hijacking on multi-use tokens; `install.sh` supports `--auto-suffix` for duplicate hostnames).
  - **Revocation rule `[Builder call]`:** `DELETE /api/v1/nodes/{id}` sets `revoked_at` (tombstone), deletes active `fleet_nodes` / `fleet_forensics` / per-node `fleet_policies`, closes the RPC tunnel, and preserves historical `entries` in the ledger. Re-enrolling the same `node_id` later creates a fresh credential row.
- **Scale & Remote Parity Alterations in `0027` `[Builder call]`:**
  - Indexes on `fleet_nodes(cluster, last_seen DESC, id)` and `fleet_nodes(last_seen DESC, id)` for cursor pagination.
  - Add `cluster TEXT NOT NULL DEFAULT ''` to `fleet_policies` for dynamic cluster-wide policy inheritance.
  - Add `node_id TEXT NOT NULL DEFAULT ''` to `dfir_snapshots` and `hardening_snapshots` for per-node drift diffing.
  - Add `node TEXT NOT NULL DEFAULT ''` to `processes` and `containers`; `fleetEntrySink` populates both and routes entries through `watchedPub` (enabling realtime IOC watchlist alerts across the whole fleet).

### 3.3 Agent, Installer, Reverse Live RPC & RBAC
- **Enrollment & Binary Distribution (`/api/v1/fleet/*`):**
  - Rate-limited per IP (10 req/min on `enroll` and `install.sh`).
  - `POST /api/v1/fleet/enroll`: validates token, verifies agent's `PublicIdentity`, generates 256-bit `node_token`, seals `{ node_token, hub_public_identity, cluster, labels }` using HPKE to agent's public key, audits `fleet_enroll`.
  - `GET /api/v1/fleet/install.sh?token=...`: verifies token, emits POSIX script that checks `uname -m`, downloads binary from `/api/v1/fleet/binary?arch=...` verifying `X-Ometsuke-SHA256`, grants non-disruptive live socket access (`setfacl` + systemd drop-in for restarts — zero Tetragon downtime `[Builder call]`), enrolls via `ometsuke agent enroll`, and starts non-root `ometsuke-agent.service` (`CAP_SYS_PTRACE` + `CAP_DAC_READ_SEARCH`; adds `CAP_KILL` + Docker/CRI access only when `--allow-remote-actions` is explicitly passed `[Builder call]`).
- **Outbound Reverse RPC (`POST /api/v1/fleet/rpc/poll` & `POST /api/v1/fleet/rpc/reply`):**
  - Both directions use `SignedEnvelope` (`Ed25519 + ML-DSA-65`) + HPKE `MLKEM768X25519` end-to-end encryption.
  - Read-only RPC methods: `kernel_live`, `firewall_live`, `memory_processes`, `memory_process`, `forensics_sweep`, `forensics_fim`, `hardening_posture`, `policies_status`.
  - Opt-in sealed action RPC: `execute_action` (`kill-process`, `pause-container`, `isolate-container`) refused unless agent started with `-allow-remote-actions` and hub PQ signature + expiry + human seal verify.
  - Per-node ingest rate limiter (bounded batch max 500 entries, 4 MiB body cap).
  - Agent `reconcileFleetPolicies` upgraded to enforce monitor-first load verification before any hub-sealed `enforce` transition (Hard Rule #4 `[Builder call]`).
- **Strict RBAC & SSH Push Gating `[Builder call]`:**
  - `GET/POST/DELETE /api/v1/nodes/tokens`, `GET/POST /api/v1/nodes/ssh-deploy`, and `DELETE /api/v1/nodes/{id}` require **`PermAdmin`** (including `GET` for token metadata and SSH logs). `POST /api/v1/nodes/{id}/actions` requires **`PermSeal`**.
  - On non-loopback hubs, `POST /api/v1/nodes/ssh-deploy` is gated behind opt-in `-allow-ssh-deploy` (default `false`); never persists SSH keys, forbids leading `-` option injection, enforces `BatchMode=yes`, `IdentitiesOnly=yes`, `StrictHostKeyChecking=accept-new`, and wipes temp key files in `defer`.
  - `GET /api/v1/stream?node=<id>` filters server-side by node; `GET /api/v1/policies?node=<id>` surfaces remote `policies_status`.

### 3.4 Console UX, Isometric Fleet View & Visual-Gate Safety (`web/`)
- **Topbar visual-gate preservation `[Builder call]`:** `Topbar.tsx` remains byte-for-byte identical to `Topbar.dc.html` at rest (preserving **195/195 visual identity checks**). Switching to a remote node happens from `/nodes` (**Inspect live**) or an accessible click-popover on the existing `Host` block (no extra visible chrome at rest). When a remote node is selected, a workspace scope banner shows `Remote node: <id> (<cluster>) · PQ-HYBRID · TUNNEL LIVE` (and warns explicitly when viewing hub-wide pages like `/health`, `/decisions`, `/settings`).
- **Dedicated Hub Day-0 fix `[Builder call]`:** `/` bypasses `/first-run` redirect whenever fleet nodes, active enrollment tokens, or `-auth-mode` are configured.
- **Scaled `/nodes` Fleet Desk + Isometric Fleet View:**
  - Toggle between **Isometric map** (custom 3D isometric SVG cluster grid in Ometsuke's flat-ink design language: nodes rendered as isometric blocks colored by status/DFIR risk with `PQ-HYBRID` and `TUNNEL` markers, clickable to inspect, grouped by cluster) and **Virtualized table** (`@tanstack/react-virtual` + server-side search/cluster/status/cursor pagination for unlimited nodes).
  - **Add node** panel: Tab 1 **1-click Post-Quantum install command** (cluster, unlimited or bounded uses, expiry, Hub URL, `--allow-remote-actions` toggle OFF by default, copyable `curl | sudo sh`, revocable tokens table); Tab 2 **Ephemeral SSH push** (1..N targets, optional `ProxyJump`, memory-only key, live per-host status).

---

## 4. Verification Plan & Maintainer Sign-Off

1. **Crypto & Unit Tests (`go test -race`):** Composite `ML-DSA-65 + Ed25519` verify/tamper/context-mismatch/replay tests; HPKE `MLKEM768X25519` round-trip & wrong-key/wrong-info rejection; SQLite `0027` migration, collision `409`, revocation, pagination; RPC broker load test with **100+ concurrent simulated PQ agents**.
2. **Real Binary E2E (`e2e/`):** Hub + enrolled PQ agents over real TLS 1.3 (`X25519MLKEM768`) verifying `enroll` → HPKE credential open → PQ-signed `heartbeat`/`ingest`/watchlist hit → PQ-encrypted Reverse RPC (`kernel_live`, `memory_processes`, `forensics_sweep`, `forensics_fim`, `hardening_posture`, `policies_status`) → `rotate` → instant `DELETE` revocation (`401`).
3. **Real Proxmox Lab VM 140 (`ometsuke-lab`, Linux 6.12 + Tetragon v1.8.0):** Live enrollment via real `install.sh` + live PQ remote inspection + visual/Playwright E2E/axe (`195` visual + `170+` E2E) + `internal/archtest` (all files ≤ 300 lines).
