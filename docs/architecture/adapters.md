# Architecture: adapters

Driven adapters implement ports from [application.md](application.md); driving adapters expose the HTTP/SSE API, the 28-tool MCP server, and the embedded React console. Adapters never import each other; shared wire/mapping code lives under `internal/adapter/shared/`. [Architecture overview](README.md)

## 1. Driven adapters

| Adapter | Role | Key behaviour |
|---|---|---|
| `tetragon` | `AgentDialer`, `Agent`, `PolicyGateway` | Unix gRPC client for Cilium Tetragon v1.8.0 events, CEL startup filters, and policy status/mode RPCs |
| `replay` | `EventSource` | Replays `tetra getevents -o json` JSONL files through the shared `tetragonmap` mapper |
| `docker`, `cri`, `workload` | `ContainerDirectory`, `CRIPauser`, `EgressTargets` | Read-only Docker socket (`GET /containers/{id}/json` + `/changes` overlay diffs, 2s timeout, bounded cache), CRI (`containerd`/`CRI-O`) pause fallback, and systemd/container cgroup discovery |
| `hostinfo` | `HostProbe` + live host readers | Read-only Linux `/proc` & host probes: kernel/BTF info, CIS/KSPP sysctl/LSM posture, Ring 0/Ring 3 process tree + `/proc/modules`, `/proc/net/{tcp,tcp6,udp}` sockets, per-PID `/proc/<pid>/{maps,smaps_rollup,status,fd,ns,exe}` memory forensics (never `/proc/<pid>/mem`), binary SHA-256 FIM & OverlayFS upperdir checks, and host DFIR sweep |
| `metrics` | `LossMeter` | Bounded loopback reader for Tetragon's Prometheus event-loss counters |
| `sqlite` | `UnitOfWork`, repositories | Single SQLite file in WAL mode: 1 writer + 4 `query_only` readers, embedded migrations, append-only audit triggers, and a 16 MB read-gated `wal_checkpoint(TRUNCATE)` bound |
| `cel`, `graphfile` | `ExpressionEngine`, graph loader | Bounded CEL compiler/evaluator (1,024 chars, 100k cost limit, 100ms soft cap) and strict YAML graph loader/saver (`0600`) |
| `policyschema`, `catalog` | `PolicySchema`, curated catalog | Pinned Tetragon v1.8.0 JSON schema validator, `InWatch` monitor rewriter, fail-closed `AddBinaryAllowlist` synthesizer, and embedded loader for 116 policies (8 categories), 7 starter packs, and 17 catalog decision graphs (18 total) |
| `judge/jev`, `judge/liquid` | `Judge` | Pinned probability judges over `shared/systemone` with retries, timeouts, and token accounting |
| `llm`, `screen` | `Explainer`, `Screener` | Five language-model protocols (`anthropic`, `openai-chat`, `openai-responses`, `gemini`, `ollama`) with fenced evidence documents and prompt-injection screening |
| `alertdelivery`, `webhook` | `AlertDelivery` | Background delivery for Webhook, SMTP Email, Telegram, Slack, PagerDuty, Syslog (RFC 5424), and OTLP/HTTP |
| `egresskernel`, `egressjournal` | `EgressKernel` | Local cgroup v2 outbound TCP allowlist enforcement and recovery journal |
| `auth`, `fleethttp`, `fleetagent`, `sshdeploy`, `response` | Auth, PQ Fleet, Actions | OIDC (PKCE + JWKS) & bearer token RBAC, Post-Quantum hybrid (`TLS 1.3 X25519MLKEM768` + composite `ML-DSA-65/Ed25519` + `HPKE MLKEM768X25519`) hub/agent reverse RPC transport, zero-persistence OpenSSH rollout runner, and sealed process/container response execution |

## 2. Driving adapters

| Adapter | Role |
|---|---|
| `httpapi` | Generated strict HTTP server from `api/openapi.yaml` (`shared/apitypes`) plus `/api/v1/stream` SSE fan-out, security headers, Host/Origin/token guards, and single-point domain-error → RFC 9457 `Problem` mapping |
| `mcp` | Opt-in loopback Streamable HTTP server at `/mcp` (`github.com/modelcontextprotocol/go-sdk`) + `ometsuke mcp-stdio` bridge. Wraps all tool results with the untrusted-data preface, redacts credentials, and logs tool/client/duration without arguments |
| `web` | Serves `internal/adapter/web/dist` embedded via `go:embed` behind the same Host check and strict CSP headers (GET/HEAD only, immutable hashed assets, `no-store` SPA fallback) |

### MCP tool roster (28 tools)

| Category | Tools | Annotation |
|---|---|---|
| **Ledger & cases** | `ledger_query`, `ledger_entry`, `process_tree`, `cases_list`, `case_read` | Read-only (`ReadOnlyHint: true`) |
| **Policies & system** | `policies_list`, `policy_validate`, `health_read`, `audit_read`, `audit_verify`, `fleet_nodes` | Read-only (`ReadOnlyHint: true`) |
| **Live observatories** | `kernel_live`, `firewall_live`, `hardening_posture`, `incident_timeline` (optional `node_id` PQ RPC) | Read-only (`ReadOnlyHint: true`) |
| **Memory & DFIR** | `memory_processes`, `memory_process`, `forensics_sweep`, `forensics_ioc_scan`, `forensics_diff`, `forensics_fim` (optional `node_id` PQ RPC) | Read-only (`ReadOnlyHint: true`) |
| **AI guard & governance** | `ai_agents_inspect`, `fleet_lateral_movement`, `seal_approvals_list`, `compliance_posture`, `gitops_manifest_preview` | Read-only (`ReadOnlyHint: true`) |
| **Audited proposals** | `policy_propose`, `case_recommend` | Non-enforcing (`DestructiveHint: false`), never alters kernel state or seals cases |

## 3. Web console (`web/`)

React 19 + TypeScript 6 + Vite 8 + Bun console following the exact same inward dependency model (enforced by ESLint `eslint-plugin-boundaries` and `max-lines: 300`):

```text
web/src/
  domain/       Pure formatters, printable(), severity/help guides (no React, no I/O)
  theme/        Generated CSS tokens & SVG icons (from docs/design/tokens.json & brand/)
  api/          ConsoleClient (single door to HTTP/SSE/generated OpenAPI types)
  components/   Custom security-console UI primitives (Tag, Seal, Panel, Rail, Menu; zero inline style)
  features/     Screen modules: overview, events, alerts, tree, kernel, memory, forensics,
                threats, decisions, graphs, policies, egress, protection, autonomy,
                actions, nodes, governance, health, audit, usage, settings, assistant, first-run
  fixtures/     Deterministic fixture client for visual checks & dev:fixtures (excluded from prod build)
  app/          Router, Shell (top bar + sidebar), Theme, Error boundaries
web/visual/     195 pixel-for-pixel mockup identity checks across dark & light themes
web/e2e/        170+ Playwright Chromium + axe-core accessibility tests against the built binary
```
