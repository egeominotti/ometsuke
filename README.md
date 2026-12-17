<p align="center">
  <img src="brand/ometsuke-lockup.svg" alt="Ometsuke" width="640">
</p>

<p align="center">
  <a href="https://github.com/egeominotti/ometsuke/actions/workflows/ci.yml"><img src="https://github.com/egeominotti/ometsuke/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="https://github.com/egeominotti/ometsuke/releases/latest"><img src="https://img.shields.io/github/v/release/egeominotti/ometsuke?sort=semver" alt="Latest release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="MIT License"></a>
  <a href="https://ometsuke.dev/demo/"><img src="https://img.shields.io/badge/live%20demo-ometsuke.dev-2f6feb.svg" alt="Live demo"></a>
</p>

<p align="center">
  <b>Free, open-source web console, decision engine, and human-sealed control plane for <a href="https://github.com/cilium/tetragon">Cilium Tetragon</a>.</b><br>
  <a href="https://ometsuke.dev/demo/">Live demo</a> · <a href="https://ometsuke.dev/docs">Documentation</a> · <a href="#install">Install</a> · <a href="CHANGELOG.md">Changelog</a>
</p>

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/egeominotti/ometsuke/main/scripts/get.sh | sh
ometsuke demo
```

The installer detects your platform (Linux `amd64`/`arm64`, macOS `arm64`), downloads the latest [GitHub release](https://github.com/egeominotti/ometsuke/releases), **verifies its SHA-256 against the release's `checksums.txt`**, and installs `ometsuke` into `~/.local/bin` without root. Run it again to upgrade; it refuses to overwrite a file it did not install. `ometsuke demo` opens the console on synthetic events at a one-time loopback link.

| Goal | Command |
|---|---|
| Pin a release | `curl -fsSL https://raw.githubusercontent.com/egeominotti/ometsuke/main/scripts/get.sh \| sh -s -- --version v0.2.0` |
| Choose the directory | `curl -fsSL https://raw.githubusercontent.com/egeominotti/ometsuke/main/scripts/get.sh \| sh -s -- --bin-dir "$HOME/bin"` |
| Also verify the build attestation (needs `gh`) | `curl -fsSL https://raw.githubusercontent.com/egeominotti/ometsuke/main/scripts/get.sh \| sh -s -- --verify-provenance` |
| Linux server: Tetragon + Ometsuke + systemd (root) | `curl -fsSL https://raw.githubusercontent.com/egeominotti/ometsuke/main/scripts/get.sh \| sudo sh -s -- --stack standalone` |
| Fleet hub (root) | `curl -fsSL https://raw.githubusercontent.com/egeominotti/ometsuke/main/scripts/get.sh \| sudo sh -s -- --stack hub` |
| Fleet node agent (root) | `curl -fsSL https://raw.githubusercontent.com/egeominotti/ometsuke/main/scripts/get.sh \| sudo OMETSUKE_FLEET_TOKEN=… sh -s -- --stack agent --hub-url https://hub.example:7070` |
| Internal or air-gapped mirror | `OMETSUKE_DOWNLOAD_URL=https://mirror.example/ometsuke sh get.sh` (mirror holds `latest` and `<tag>/` files) |

<details>
<summary>Read the script before running it</summary>

```sh
curl -fsSLO https://raw.githubusercontent.com/egeominotti/ometsuke/main/scripts/get.sh
less get.sh
sh get.sh --help
sh get.sh
```

The installer runs nothing it has not checked against the release's `checksums.txt`. With `--stack` it runs that archive's own [`install-stack.sh`](scripts/install-stack.sh), which downloads Tetragon v1.8.0 from Cilium's GitHub release, checks it against the checksum file published beside it, and runs Tetragon's installer as root.
</details>

**No install needed to look around:** [ometsuke.dev/demo](https://ometsuke.dev/demo/) runs the real console in your browser on synthetic data; nothing leaves the page.

**From source:** `go build -o ometsuke ./cmd/ometsuke` with Go 1.27 (the console is pre-built and embedded), or `./scripts/install.sh` from a checkout. [Installation guide](docs/installation.md)

## What it is

Tetragon gives Linux operators deep eBPF visibility and kernel-level enforcement, but ships as a CLI and raw JSON stream. Ometsuke runs as a single Go binary (with its React console embedded) beside Tetragon on one host or across a fleet, turning raw kernel events into a queryable ledger, folded process lineages, versioned decision graphs, calibrated risk cases, and audited, human-sealed policy workflows.

The name comes from the *ōmetsuke* (大目付), the chief inspectors of the Tokugawa shogunate.

## Core principles

- **No automatic enforcement.** Models, judges, and MCP agents can never kill a process, isolate a container, or switch a policy to `enforce`. Every kernel mutation, graph edit, and response action requires an explicit human **seal** with an operator identity and reason recorded in the append-only audit log.
- **Calibrated judgment, bounded AI.** Versioned YAML decision graphs combine fast, bounded CEL predicates, optional pinned probability judges (`jev`, `Liquid AI`), and `investigated` LLM branches before opening a case for review. Every claim cites numbered ledger entries.
- **Event text is hostile.** Command lines, paths, arguments, and container names are attacker-controlled data: rendered strictly as text via `printable()`, screened for prompt injection, and redacted before leaving the host.
- **Everything is an API.** Tetragon, Docker, judges, LLMs, alert channels, and storage sit behind Go ports. OpenAPI (`api/openapi/`) is the single source of truth for the HTTP wire format, the console, and MCP tools.

## Quick start

After [installing](#install):


### 1. Try the console locally (macOS or Linux, no Tetragon needed)

```sh
ometsuke demo                                                  # isolated synthetic demo
ometsuke -replay testdata/recordings/lab-docker-exec.jsonl      # real Debian Tetragon recording (from a checkout)
```

Open the one-time loopback link printed to standard error (`http://127.0.0.1:7070/#k=...`). Its fragment carries this run's mutation token.

### 2. Run beside Tetragon on Linux

Use an account permitted to open Tetragon's Unix socket (or let the installer set up Tetragon and systemd with `--stack standalone`; see the [systemd guide](docs/systemd.md)):

```sh
./ometsuke -tetragon unix:///var/run/tetragon/tetragon.sock \
  -tetragon-metrics http://127.0.0.1:2112/metrics
```

Start with neither `-tetragon` nor `-replay` to connect from the first-run screen. [Operations guide](docs/operations.md)

### 3. Post-Quantum Zero-Trust multi-host fleet & Kubernetes

Deploy Ometsuke as a hub with OIDC or static token RBAC (`-auth-mode=oidc|token`, TLS 1.3 `X25519MLKEM768`, `-allowed-hosts`) and enroll unlimited Linux servers with zero inbound ports on managed hosts via the 1-click SHA-256 installer (`Add node` on `/nodes`), optional ephemeral SSH push, `ometsuke agent enroll`, or the bundled Helm chart (`deploy/helm/ometsuke/`). Every agent envelope is signed with composite `ML-DSA-65 + Ed25519` and encrypted end-to-end with `HPKE MLKEM768X25519` over an outbound Reverse Live RPC tunnel. [Fleet and Auth guide](docs/fleet-and-auth.md)

## Capabilities

| Area | What it provides |
|---|---|
| **Watch** (`Overview`, `Events`, `Process tree`, `Kernel live`, `Memory forensics`, `Incident timeline`) | SQLite WAL ledger with live SSE updates, hold/resume, density windows (1–60m + real-time), host/node & CEL filtering, linear `exec` folding, Docker overlay diffs, real-time Ring 0 / Ring 3 SVG kernel topology (`/kernel-live`), per-process VMA/FD/namespace/SHA-256 memory forensics (`/memory`), MITRE ATT&CK kill-chain timelines (`/threats/timeline`), and keyboard-driven **Command Palette** (`Cmd/Ctrl+K`) for rapid section jumping, node scoping, and theme switching. |
| **Threat signals & Alert** | Local correlation of temporary-directory executions, TCP connects, and credential file opens, plus background delivery over **Webhook, SMTP Email, Telegram, Slack, PagerDuty, Syslog (RFC 5424), and OTLP/HTTP** with per-channel receipts and retry handoff. [Alert guide](docs/alerts.md) |
| **Decision graphs & Cases** | Interactive DAG maps, bounded CEL rules, pinned probability judges (`jev`, `Liquid AI`), AI `investigated` graph steps (`J-7`), comparative replay across revisions/thresholds (`J-8`: `/graphs/compare`), visual/YAML live Graph Editor with sealed `0600` saves & hot-reload (`J-9`: `/graphs/editor`), **18 decision graphs** (built-in `exec-in-container` + **17 curated catalog graphs** at `/graphs/catalog`), evidence-cited explanations, Q&A, case policy drafts (`E-8`), and sealed response execution (`E-7`: `/actions/execute`, including non-destructive `freeze-process` / `SIGSTOP`). |
| **Policies, Hardening & Firewall** | Tetragon JSON schema validation, monitor-first loading, **116 curated monitor-first TracingPolicies** (`policies/*.yaml`) across **8 categories** with **7 starter packs**, fail-closed binary allowlist synthesis, live CIS/KSPP **Kernel hardening** audit (`/policies/hardening`), sealed mode switches, reconnect restore, autonomous watch profiles, cgroup outbound TCP workload firewall (`/protection/egress`), and real-time **Firewall live** SVG topology (`/protection/egress/live`). [Workload firewall](docs/workload-egress.md) |
| **DFIR, Audit, Multi-host & Auth** | Host-wide **DFIR sweep** (`/forensics`: kernel taint, hidden-PID cross-view, persistence & SUID/GTFOBins, persistent baseline **Drift Diff**, **Binary FIM & OverlayFS**, **DNS tunneling**, persistent **IOC watchlist** with STIX 2.1/CSV/JSON import & live matching, SHA-256 **audit hash-chain**, JSON/Markdown/STIX 2.1/SARIF/Ed25519-signed `.tar.gz` bundles), OIDC/token RBAC (`S-7`), **Post-Quantum Zero-Trust infinite-node fleet** (`TLS 1.3 X25519MLKEM768`, composite `ML-DSA-65 + Ed25519`, `HPKE MLKEM768X25519`, Isometric 3D Fleet Map, 1-click installer, ephemeral SSH push, outbound Reverse Live RPC `?node=`, cross-node IOC hunting on `/nodes`), Prometheus `/metrics`, ledger archiving, and `Model usage` accounting. [Forensics guide](docs/forensics.md) |
| **MCP for AI agents** | Opt-in loopback `/mcp` Streamable HTTP server + `ometsuke mcp-stdio` bridge exposing **28 MCP tools**: **26 read-only inspection, fleet, AI-agent guard, governance & DFIR tools** (ledger, policies, cases, health, audit, `audit_verify`, `fleet_nodes`, `fleet_lateral_movement`, `ai_agents_inspect`, `seal_approvals_list`, `compliance_posture`, `gitops_manifest_preview`, `kernel_live`, `firewall_live`, `memory_processes`, `memory_process`, `forensics_sweep`, `forensics_ioc_scan`, `forensics_diff`, `forensics_fim`, `hardening_posture`, `incident_timeline` — with optional `node_id` remote PQ RPC inspection) and **2 audited non-enforcing proposal tools** (`policy_propose`, `case_recommend`). Agent drafts stay `Unproven` outside `kept_policies`. |

## Screenshots

All screenshots show the embedded console at 1440×1000 in dark and light themes (automatically following OS preference, overridable in the Operator menu).

| Screen | Dark | Light |
|---|---|---|
| Overview | [<img src="docs/screenshots/overview-dark.png" alt="Overview, dark" width="400">](docs/screenshots/overview-dark.png) | [<img src="docs/screenshots/overview-light.png" alt="Overview, light" width="400">](docs/screenshots/overview-light.png) |
| Events | [<img src="docs/screenshots/events-dark.png" alt="Events, dark" width="400">](docs/screenshots/events-dark.png) | [<img src="docs/screenshots/events-light.png" alt="Events, light" width="400">](docs/screenshots/events-light.png) |
| Process tree | [<img src="docs/screenshots/process-tree-dark.png" alt="Process tree, dark" width="400">](docs/screenshots/process-tree-dark.png) | [<img src="docs/screenshots/process-tree-light.png" alt="Process tree, light" width="400">](docs/screenshots/process-tree-light.png) |
| Decision graphs | [<img src="docs/screenshots/graphs-dark.png" alt="Decision graphs, dark" width="400">](docs/screenshots/graphs-dark.png) | [<img src="docs/screenshots/graphs-light.png" alt="Decision graphs, light" width="400">](docs/screenshots/graphs-light.png) |
| Case | [<img src="docs/screenshots/case-dark.png" alt="Case, dark" width="400">](docs/screenshots/case-dark.png) | [<img src="docs/screenshots/case-light.png" alt="Case, light" width="400">](docs/screenshots/case-light.png) |
| Policy | [<img src="docs/screenshots/policy-dark.png" alt="Policy, dark" width="400">](docs/screenshots/policy-dark.png) | [<img src="docs/screenshots/policy-light.png" alt="Policy, light" width="400">](docs/screenshots/policy-light.png) |

Additional captures (`alert`, `threats`, `health`, `model-usage`) live in [docs/screenshots/](docs/screenshots/).

## CLI subcommands

| Command | Purpose |
|---|---|
| `ometsuke [flags]` | Run the console, HTTP/SSE API, decision engine, and optional `/mcp` endpoint |
| `ometsuke demo` | Launch an isolated console on bundled synthetic events and demo firewall data |
| `ometsuke agent [enroll]` | Enroll Post-Quantum hybrid keys (`ML-DSA-65 + Ed25519 + HPKE`) and run as a remote node agent with outbound Reverse Live RPC |
| `ometsuke mcp-stdio -server http://127.0.0.1:7070/mcp` | Bridge a local stdio MCP client to a running `-mcp` instance |
| `ometsuke benchmark [-format json\|markdown]` | Run the Section 7 precision/recall and noise-reduction benchmark harness |
| `ometsuke backup-ledger` | Write an owner-only (`0600`), integrity-checked SQLite snapshot while running ([Backup guide](docs/backup-recovery.md)) |
| `ometsuke verify-audit` | Verify the cryptographic SHA-256 hash chain across every row of the append-only audit log |
| `ometsuke prune-ledger -days N` | Archive expired ledger rows into `0600` gzipped NDJSON under `<data>/archives/` and prune SQLite |
| `ometsuke standby-sync -hub https://... -dest <db>` | Pull verified hot SQLite snapshots (`GET /api/v1/admin/ledger-snapshot`) for active-passive HA standby failover (`-interval` for periodic sync) |
| `ometsuke egress-prepare` / `egress-restore` | Prepare or restore local cgroup workload firewall state ([Firewall guide](docs/workload-egress.md)) |

## Configuration

Flags override environment variables, which override the optional `0600` `KEY=VALUE` file (`-config`). Keep credentials in the environment or that file; Settings displays provenance without echoing secrets.

| Flag | Environment | Default | Description |
|---|---|---|---|
| `-tetragon` | `OMETSUKE_TETRAGON` | | Live Tetragon socket (`unix:///var/run/tetragon/tetragon.sock`); excludes `-replay` |
| `-tetragon-filter` | `OMETSUKE_TETRAGON_FILTER` | | Startup CEL event filter evaluated inside Tetragon |
| `-tetragon-metrics` | `OMETSUKE_TETRAGON_METRICS` | unset | Loopback HTTP endpoint for Tetragon event-loss counters |
| `-docker` | `OMETSUKE_DOCKER` | `unix:///var/run/docker.sock` | Read-only Docker socket for container metadata and `/changes` diffs, or `off` |
| `-replay` | `OMETSUKE_REPLAY` | | Tetragon JSON export (`tetra getevents -o json`) to ingest; excludes `-tetragon` |
| `-replay-speed` | `OMETSUKE_REPLAY_SPEED` | `0` | Speed multiplier (`0` ingests as fast as possible) |
| `-listen` | `OMETSUKE_LISTEN` | `127.0.0.1:7070` | Bind address (must be loopback unless `-auth-mode` + TLS + `-allowed-hosts` are configured) |
| `-data` | `OMETSUKE_DATA` | `./ometsuke-data` | Data directory (`0700`); SQLite files and saved graphs are `0600` |
| `-policies` | `OMETSUKE_POLICIES` | `<data>/policies` | Directory of TracingPolicy YAML files imported at startup |
| `-graphs` | `OMETSUKE_GRAPHS` | embedded + `<data>/graphs` | Directory of decision graph YAML files overriding embedded graphs by name |
| `-operator` | `OMETSUKE_OPERATOR` | OS user | Operator name stamped on seals in loopback mode |
| `-operator-link` | `OMETSUKE_OPERATOR_LINK` | `stderr` | `file` writes the one-time link to `<data>/operator.url` (`0600`) |
| `-config` | `OMETSUKE_CONFIG` | unset | Path to an owner-only (`0600`) `KEY=VALUE` configuration file |
| `-mcp` | `OMETSUKE_MCP` | `false` | Enable loopback `/mcp` endpoint (28 MCP tools: 26 read-only inspection, DFIR & governance tools + 2 audited proposal tools) |
| `-cri` | `OMETSUKE_CRI` | unset | Optional CRI (`containerd`/`CRI-O`) Unix socket fallback for sealed container pause |
| `-dfir-interval` | `OMETSUKE_DFIR_INTERVAL` | `0` (off) | Periodic host DFIR & hardening baseline snapshot interval (e.g. `15m`) |
| `-retention-days` | `OMETSUKE_RETENTION_DAYS` | `0` (keep) | Automatic ledger archiving (`0600` `.jsonl.gz`) & pruning threshold in days |
| `-metrics-expose` | `OMETSUKE_METRICS_EXPOSE` | `false` | Expose loopback-only Prometheus `/metrics` endpoint |
| `-require-four-eyes` | `OMETSUKE_REQUIRE_FOUR_EYES` | `false` | Require a single-use cosigned Four-Eyes approval ID for policy enforce, actions, egress, autonomy, and SSH deploy ([Governance](docs/enterprise-governance.md)) |
| `-allow-ssh-deploy` | `OMETSUKE_ALLOW_SSH_DEPLOY` | `false` | Allow admin ephemeral SSH agent deployment on non-loopback hubs |
| `-hub-public-url` | `OMETSUKE_HUB_PUBLIC_URL` | unset | Externally reachable hub URL advertised in generated `install.sh` commands |
| `-agent-binaries` | `OMETSUKE_AGENT_BINARIES` | unset | Directory serving `ometsuke-linux-{amd64,arm64}` binaries with `X-Ometsuke-SHA256` |
| `-worm-s3-*` | `OMETSUKE_WORM_S3_*` | unset | S3 Object Lock (`COMPLIANCE`) WORM audit uploads (`-worm-s3-endpoint`, `-worm-s3-bucket`, `-worm-s3-region`, `-worm-s3-prefix`, `-worm-s3-interval`, `-worm-s3-retention-days` + `OMETSUKE_WORM_S3_ACCESS_KEY`/`SECRET_KEY`) |
| | `OMETSUKE_SIGNING_KEY` | unset | Optional `0600` Ed25519 PEM key to sign `.tar.gz` forensic evidence bundles |
| `-auth-mode` | `OMETSUKE_AUTH_MODE` | `loopback` | `loopback`, `oidc`, or `token` ([Fleet & Auth reference](docs/fleet-and-auth.md)) |
| `-allowed-hosts` | `OMETSUKE_ALLOWED_HOSTS` | unset | Comma-separated `Host` headers permitted when authentication is enabled |
| `-oidc-cluster-claim` | `OMETSUKE_OIDC_CLUSTER_CLAIM` | `ometsuke_clusters` | OIDC claim listing allowed tenant clusters for multi-tenant RBAC |
| | `OMETSUKE_JUDGE`, `TYPESAFE_API_KEY`, `LIQUID_API_KEY` | unset | Calibrated probability judge selection and credentials |
| | `OMETSUKE_LLM_PROVIDER`, `OMETSUKE_LLM_MODEL`, `OMETSUKE_LLM_BASE_URL`, `OMETSUKE_LLM_API_KEY`, `OMETSUKE_LLM_FORMAT` | `anthropic` / `schema` | LLM protocol (`anthropic`, `openai-chat`, `openai-responses`, `gemini`, `ollama`) and credentials ([Model guide](docs/language-models.md)) |
| | `OMETSUKE_BUDGET_USD`, `OMETSUKE_BUDGET_WHEN_OUT` | `1.00` / `person` | Daily UTC spend cap and fallback (`person` or `record`) |
| `-version` | | | Print version and exit |

## Architecture & security model

Ometsuke enforces a strict inward-pointing four-layer clean architecture (`domain` → `app` → `adapter` → `bootstrap`), verified on every test run by `internal/archtest` (including a hard 300-line limit on every hand-written file).

```mermaid
flowchart LR
  src["Tetragon gRPC / Replay / Fleet Agents"]
  subgraph adapters["internal/adapter"]
    in["tetragon · replay · fleethttp · docker"]
    db[("SQLite WAL\n1 writer · 4 readers")]
    api["httpapi · mcp · web (go:embed)"]
    ai["cel · jev · liquid · llm · alertdelivery"]
  end
  subgraph app["internal/app"]
    core["ingest · view · decide · cases · policies · proposals · alerts · fleet · actions"]
  end
  subgraph domain["internal/domain"]
    rules["ledger · decision · policy · audit · proposal · auth · fleet · alert"]
  end
  src --> in --> core --> db
  core <--> ai
  db --> core --> api
  core -.-> rules
```

- **Strict browser & API boundaries:** Every response sets strict CSP (`'self'`, no inline scripts/styles, no remote assets, self-hosted fonts), `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, and `Cache-Control: no-store` on `/api`. Mutations require same-origin checks plus either the per-run `Ometsuke-Token` (loopback mode) or an authenticated `operator`/`admin` session/bearer token.
- **Data at rest:** Missing data directories are created `0700`; SQLite databases, WAL files, saved graph revisions, and `operator.url` are `0600`. An exclusive lock prevents two instances from opening the same data directory.
- **Honest boundaries:** Tetragon's Unix socket has no authentication—keep it restricted to trusted accounts. On a host where an attacker already has root, kernel events can be forged. Docker overlay diffs do not cover bind mounts or `tmpfs` volumes. Hosted judge threshold calibration and Linux `arm64` `Override` enforcement depend on real provider keys and target hardware. [Runtime & security architecture](docs/architecture/runtime.md) · [Security policy](SECURITY.md)

## Development, testing & releases

Needs **Go 1.27** for the binary and the **Bun** version pinned in `web/package.json` for frontend development:

```sh
go test -race ./...                                  # Go unit, contract, archtest & binary e2e
bun install --cwd web --frozen-lockfile              # install locked frontend packages
bun check --cwd web && bun run --cwd web --bun lint  # TypeScript + ESLint boundaries & max-lines
bun run --cwd web --bun test                         # Vitest unit tests
bun run --cwd web --bun visual                       # pixel-for-pixel mockup identity (dark & light)
bun run --cwd web --bun build                        # rebuild committed internal/adapter/web/dist
bun run --cwd web --bun e2e                          # Playwright Chromium + axe accessibility on real binary
```

Releases publish `linux/amd64`, `linux/arm64`, and `darwin/arm64` archives with `checksums.txt`, CycloneDX SBOMs (Go + embedded web packages), `THIRD_PARTY_NOTICES`, and Sigstore SLSA build-provenance attestations (`gh attestation verify`).

## Documentation & license

- **Guides:** [Operations](docs/operations.md) · [Fleet & Auth](docs/fleet-and-auth.md) · [AI-Agent Guard](docs/ai-agent-guard.md) · [Enterprise Governance](docs/enterprise-governance.md) · [Alerts](docs/alerts.md) · [Language models](docs/language-models.md) · [Threat investigation](docs/threat-investigation.md) · [Workload firewall](docs/workload-egress.md) · [Systemd](docs/systemd.md) · [Backup & recovery](docs/backup-recovery.md)
- **Specs & internals:** [Product requirements](docs/product-requirements.md) · [Architecture](docs/architecture/README.md) · [Formal verification (TLA+)](docs/formal-verification.md) · [Decision graphs](docs/decision-graph.md) · [Research notes](docs/research/README.md) · [Changelog](CHANGELOG.md)
- **Contributing:** Read [CONTRIBUTING.md](CONTRIBUTING.md) and [AGENTS.md](AGENTS.md).

Ometsuke is free and open source under the [MIT License](LICENSE) (embedded fonts under SIL OFL 1.1). Every feature, the documentation, and the live demo are free; there are no paid tiers. Ometsuke is an independent project and is not affiliated with or endorsed by Cilium, Isovalent, Cisco, or the CNCF.
