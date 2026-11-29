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

## 2. Multi-Host Hub & Node Agents (S-8)

Set `OMETSUKE_FLEET_NODE_TOKEN` on the hub and `OMETSUKE_FLEET_TOKEN` on each node agent:

```sh
# On each Linux host or Kubernetes node:
export OMETSUKE_FLEET_TOKEN="shared-node-secret"
ometsuke agent -hub https://console.example.com -node-id worker-01 -cluster prod-eu
```

Hub endpoints:
- Node agents (Bearer node token): `POST /api/v1/fleet/heartbeat`, `POST /api/v1/fleet/ingest`, `POST /api/v1/fleet/forensics` (periodic node DFIR & hardening posture reports), `GET /api/v1/fleet/policies?node_id=...`
- Operators/Admins: `GET /api/v1/nodes`, `GET /api/v1/nodes/{id}`, `GET/POST /api/v1/nodes/{id}/policies` (`all` targets the whole fleet; every policy assignment requires an operator seal and reason), `GET /api/v1/nodes/forensics` (fleet-wide DFIR posture), and `GET /api/v1/nodes/ioc-hunt?q=...` (cross-node IOC hunt across persisted fleet reports and ledger entries).

### Turnkey Installers & Packaging

- **Kubernetes (Tetragon + Hub + Agent DaemonSet):** `deploy/helm/ometsuke/` and distroless container `deploy/docker/Dockerfile`
- **Linux hosts (Tetragon + Ometsuke systemd):** `sudo ./scripts/install-stack.sh --standalone` (or `--hub` / `--agent --hub-url https://...`)
- **Native `.deb` / `.rpm` packages:** `deploy/packaging/build-deb.sh` and `deploy/packaging/nfpm.yaml`

## 3. Curated Detection Catalog & Section 7 Benchmarks

- **Policies (`policies/`):** `ometsuke-reverse-shell`, `ometsuke-credential-theft`, `ometsuke-crypto-miner`, `ometsuke-container-escape`, `ometsuke-anomalous-egress`. Every policy defaults to `policy-mode: monitor`, passes Tetragon v1.8.0 schema validation, and remains unproven until loaded on a Linux kernel.
- **Decision Graphs (`graphs/catalog/`):** `reverse-shell.yaml`, `credential-theft.yaml`, `container-escape.yaml`, `anomalous-egress.yaml` (compiled against `cel-go`).
- **Benchmark Harness:**

```sh
ometsuke benchmark                   # Markdown comparison table (static-rules vs graph+judge vs llm-only)
ometsuke benchmark -format json      # JSON report with precision, recall, F1, ECE, latency and cost/1k events
ometsuke benchmark -corpus my.json   # Evaluate a custom labeled scenario corpus
```

## 4. Enterprise Alert Channels, SIEM Export & Sealed Actions (E-7)

- **Delivery channels (`internal/adapter/alertdelivery`):** Webhook, SMTP email, Telegram, **Slack** (Block Kit webhook), **PagerDuty** (Events API v2), **Syslog RFC 5424** (TCP/TLS), and **OTLP/HTTP** (`/v1/logs`).
- **Sealed response actions (`internal/domain/action`, `internal/adapter/response`, `internal/adapter/cri`):** `kill-process`, `pause-container` (via Docker or CRI `containerd`/`CRI-O` socket configured by `-cri`), and `isolate-container` (disconnects container networks via Docker Unix socket). Every execution strictly requires an approved human `audit.Seal` and refuses PID 0, PID 1, or Ometsuke's own PID.
