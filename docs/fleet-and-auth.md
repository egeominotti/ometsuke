# Multi-Host Fleet, Authentication, Detection Catalog and Enterprise Delivery

This guide covers the open-source multi-host hub, OIDC/RBAC authentication, curated detection catalog, Section 7 benchmark harness, enterprise alert/SIEM channels, sealed response actions, and turnkey installers.

## 1. Authentication, RBAC and TLS (S-7)

By default Ometsuke binds strictly to loopback (`127.0.0.1:7070`) with a per-run operator link.
Non-loopback listeners are refused unless authentication (`-auth-mode oidc` or `bearer`) and TLS (`-tls-cert` + `-tls-priv`, or `-allow-insecure-http` behind a TLS proxy) are enabled.

### Roles

| Role | Permissions |
|---|---|
| `viewer` | Read ledger, process trees, cases, policies, health, fleet nodes and `/api/v1/auth/me` |
| `operator` | Viewer permissions plus sealing cases, loading watch policies and switching enforcement modes |
| `admin` | Operator permissions plus provider settings, notification channels and fleet policy assignments |

### OIDC example

```sh
export OMETSUKE_OIDC_CLIENT_SECRET="..."
export OMETSUKE_SESSION_SECRET="$(openssl rand -hex 32)"

ometsuke \
  -listen 0.0.0.0:7070 \
  -allowed-hosts console.example.com \
  -tls-cert /etc/ometsuke/tls.crt \
  -tls-priv /etc/ometsuke/tls.key \
  -auth-mode oidc \
  -oidc-issuer https://accounts.google.com \
  -oidc-client-id ometsuke-web \
  -oidc-redirect-url https://console.example.com/auth/callback \
  -oidc-role-claim groups \
  -oidc-admin-groups sec-admins \
  -oidc-operator-groups secops \
  -auth-default-role viewer
```

### Static token example

```sh
export OMETSUKE_AUTH_TOKENS="tok-admin-secret:admin:alice@example.com,tok-ro-secret:viewer:ci-bot"
ometsuke -listen 0.0.0.0:7070 -allowed-hosts console.example.com \
  -tls-cert /etc/ometsuke/tls.crt -tls-priv /etc/ometsuke/tls.key \
  -auth-mode bearer
```

## 2. Post-Quantum Zero-Trust Unlimited Multi-Node Fleet (S-8)

Ometsuke supports unlimited remote Linux servers and Kubernetes nodes with **zero inbound ports** on managed hosts, using Go 1.27 standard-library hybrid Post-Quantum cryptography (`crypto/mldsa`, `crypto/hpke`, `crypto/tls`, `crypto/ed25519`, `crypto/sha3`):

- **Transport:** Mandatory HTTPS TLS 1.3 negotiating `X25519MLKEM768` (FIPS 203 hybrid KEM) for non-loopback hubs.
- **Per-request composite signatures:** Every agent request and hub RPC command carries a JSON `SignedEnvelope` signed by **both `ML-DSA-65` (FIPS 204) and `Ed25519`**, with domain-separated FIPS 204 contexts, `±30s` timestamp enforcement, and a 128-bit anti-replay nonce cache.
- **End-to-end HPKE encryption:** Initial enrollment credentials, 12-hour automatic key rotations, and Reverse Live RPC payloads are sealed with **HPKE `MLKEM768X25519` + `HKDF-SHA256` + `AES-256-GCM`**.
- **Anti-hijack & instant revocation:** Enrollment tokens are stored only as SHA3-256 digests (`max_uses=0` allows unlimited fleet rollouts until TTL/revocation); active `node_id` collisions fail with `409 Conflict`. `DELETE /api/v1/nodes/{id}` severs the node's live reverse tunnel immediately (`503`) and rejects future credentials (`401`) while preserving historical ledger entries.

### Option A: 1-Click Self-Hosted Installer (recommended)

Open `/nodes` → **Add node** (or `POST /api/v1/nodes/tokens`) to mint a scoped enrollment token and run on any Linux server:

```sh
curl -fsSL 'https://hub.example.com:7070/api/v1/fleet/install.sh?token=omk_enr_...&cluster=prod-eu' | sudo sh
```

The installer downloads the hub's self-hosted binary (`/api/v1/fleet/binary?arch=amd64|arm64`), verifies its `X-Ometsuke-SHA256` digest, grants non-disruptive `setfacl` access to `/var/run/tetragon/tetragon.sock` without restarting Tetragon, runs `ometsuke agent enroll` into `0600 /var/lib/ometsuke-agent/credentials.json`, and starts hardened `ometsuke-agent.service` (with remote actions **disabled by default**, `-allow-remote-actions=false`).

### Option B: Ephemeral Zero-Persistence SSH Push

Enable `-allow-ssh-deploy` on non-loopback hubs (loopback hubs allow admin SSH push directly) and submit 1..500 targets (`user@host[:port]`) plus an optional `ProxyJump` bastion and operator seal reason from `/nodes` → **Add node** → **Ephemeral SSH push** (`POST /api/v1/nodes/ssh-deploy`). Strict OpenSSH argument arrays block option/shell injection, and any pasted private key is written solely to a `0600` temp file zeroed and removed on job completion — never stored in SQLite or logs.

### Hub & Agent Flags and Endpoints

- **Hub flags:** `-agent-binaries <dir>` (serves `ometsuke-linux-{amd64,arm64}` with `X-Ometsuke-SHA256`), `-hub-public-url <https://...>`, `-allow-ssh-deploy`. Hub persists its Post-Quantum identity at `0600 <data>/fleet-hub.key`.
- **Agent CLI:** `ometsuke agent enroll -hub <https://...> -token <tok> [-cluster ...] [-credentials ...] [-hub-ca ...]` and `ometsuke agent -credentials <path> [-allow-remote-actions=false]`.
- **Live remote inspection (`?node=<id>`):** Select any node in `/nodes` (Table or **Isometric 3D Fleet Map**) and click **Inspect live** to proxy `/kernel-live`, `/protection/egress/live`, `/memory`, `/forensics`, `/policies/hardening`, `/policies`, and `/events` live over that node's outbound PQ reverse tunnel.
- **RBAC permissions for fleet endpoints:**
  - `PermRead` (`viewer`+): `GET /api/v1/nodes/page` (cursor-paginated + fleet summary + `tls_kex` + `tunnel_live`), `GET /api/v1/nodes/{id}/policies`, `GET /api/v1/nodes/forensics`, `GET /api/v1/nodes/ioc-hunt`, and `GET /api/v1/nodes/lateral-movement` (all filtered by tenant cluster scope).
  - `PermSeal` (`operator`+): `POST /api/v1/nodes/{id}/actions` (refused unless the node opted in with `-allow-remote-actions`; Four-Eyes gated when `-require-four-eyes` is enabled).
  - `PermAdmin` (`admin`): `GET/POST/DELETE /api/v1/nodes/tokens`, `POST/GET /api/v1/nodes/ssh-deploy`, `DELETE /api/v1/nodes/{id}`, `POST /api/v1/nodes/{id}/policies`, `POST /api/v1/nodes/policy-rollout`, and `GET /api/v1/admin/*`.

### Turnkey Installers & Packaging

- **Kubernetes (Tetragon + Hub + Agent DaemonSet):** `deploy/helm/ometsuke/` and distroless container `deploy/docker/Dockerfile`
- **Linux hosts (Tetragon + Ometsuke systemd):** `sudo ./scripts/install-stack.sh --standalone` (or `--hub` / `--agent --hub-url https://...`)
- **Native `.deb` / `.rpm` packages:** `deploy/packaging/build-deb.sh` and `deploy/packaging/nfpm.yaml`

## 3. Curated Detection Catalog & Section 7 Benchmarks

- **Policies (`policies/`):** **116 curated monitor-first TracingPolicies** across **8 categories** and **7 starter packs** (including `ometsuke-reverse-shell`, `ometsuke-credential-theft`, `ometsuke-crypto-miner`, `ometsuke-container-escape`, `ometsuke-anomalous-egress`, and the `ai-agent-runtime-guard` pack). Every policy defaults to `policy-mode: monitor`, passes Tetragon v1.8.0 schema validation, and remains unproven until loaded on a Linux kernel.
- **Decision Graphs (`graphs/catalog/`):** **18 decision graphs** (**17 curated catalog templates** in `graphs/catalog/`, including `reverse-shell.yaml`, `credential-theft.yaml`, `container-escape.yaml`, `anomalous-egress.yaml`, and `ai-agent-hijack.yaml`, plus the embedded `exec-in-container` graph, compiled against `cel-go`).
- **Benchmark Harness:**

```sh
ometsuke benchmark                   # Markdown comparison table (static-rules vs graph+judge vs llm-only)
ometsuke benchmark -format json      # JSON report with precision, recall, F1, ECE, latency and cost/1k events
ometsuke benchmark -corpus my.json   # Evaluate a custom labeled scenario corpus
```

## 4. Enterprise Alert Channels, SIEM Export & Sealed Actions (E-7)

- **Delivery channels (`internal/adapter/alertdelivery`):** Webhook, SMTP email, Telegram, **Slack** (Block Kit webhook), **PagerDuty** (Events API v2), **Syslog RFC 5424** (TCP/TLS), and **OTLP/HTTP** (`/v1/logs`).
- **Sealed response actions (`internal/domain/action`, `internal/adapter/response`, `internal/adapter/cri`):** `freeze-process` (non-destructive `SIGSTOP` freeze in RAM for forensic inspection), `kill-process`, `pause-container` (via Docker or CRI `containerd`/`CRI-O` socket configured by `-cri`), and `isolate-container` (disconnects container networks via Docker Unix socket). Every execution strictly requires an approved human `audit.Seal` and refuses PID 0, PID 1, or Ometsuke's own PID.
