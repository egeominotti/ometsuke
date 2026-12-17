# Operating Ometsuke beside Tetragon

Tetragon's Unix gRPC socket grants kernel policy authority to any account that can open it. Run Ometsuke under a dedicated system account, keep its HTTP listener on loopback (unless OIDC/token RBAC + TLS + `-allowed-hosts` are configured), and require explicit human seals for every policy, graph, firewall, and response change. [Lab validation report](research/lab-validation-v0.1.0.md) · [Security policy](../SECURITY.md)

## 1. Starting the console

To try Ometsuke locally without Tetragon, run `ometsuke demo` or `ometsuke -replay testdata/recordings/lab-docker-exec.jsonl`. [Installation guide](installation.md)

Beside a live Cilium Tetragon agent on Linux:

```sh
ometsuke -listen 127.0.0.1:7070 -data /var/lib/ometsuke \
  -tetragon unix:///var/run/tetragon/tetragon.sock \
  -tetragon-metrics http://127.0.0.1:2112/metrics
```

- **State & credentials:** Create `-data` with mode `0700`. SQLite files, WAL files, saved graphs, and `operator.url` are created `0600`. An exclusive directory lock prevents concurrent instances from sharing one data directory.
- **Operator link:** Printed once to `stderr` by default, or written to `<data>/operator.url` (`0600`) with `-operator-link=file`. The `#k=<token>` fragment rotates on every restart and is stripped by the browser after session verification.
- **Remote access over SSH:** Keep Ometsuke bound to `127.0.0.1` on the Linux host and forward locally (including via a Proxmox/Tailscale jump host):

```sh
ssh -N -J root@jump-host -L 127.0.0.1:7071:127.0.0.1:7070 root@ometsuke-host
```

For unattended service supervision, hot backups, and multi-host fleet mode, see [systemd.md](systemd.md), [backup-recovery.md](backup-recovery.md), and [fleet-and-auth.md](fleet-and-auth.md).

## 2. Dedicated socket group and read-only forensics capabilities

Grant the dedicated `ometsuke` user access to Tetragon's socket via a `tetragon.service` drop-in that waits for socket creation before running `chgrp`:

```ini
[Service]
ExecStartPost=/usr/bin/timeout 20 /bin/sh -ec 'until test -S /var/run/tetragon/tetragon.sock; do sleep 0.1; done; exec /usr/bin/chgrp ometsuke /var/run/tetragon/tetragon.sock'
```

To enable full cross-UID read-only **Memory forensics** (`/proc/<pid>/{maps,smaps_rollup,fd,ns}`) and **DFIR sweep** without running Ometsuke as `root`, install the optional drop-in [`deploy/systemd/ometsuke-forensics.conf`](https://github.com/egeominotti/ometsuke/blob/main/deploy/systemd/ometsuke-forensics.conf) (`CAP_SYS_PTRACE` and `CAP_DAC_READ_SEARCH`). [Forensics guide](forensics.md)

## 3. Configuration precedence

Precedence is strictly **CLI flags > environment variables > `0600` config file (`-config` / `OMETSUKE_CONFIG`)**:

```dotenv
OMETSUKE_LISTEN=127.0.0.1:7070
OMETSUKE_TETRAGON=unix:///var/run/tetragon/tetragon.sock
OMETSUKE_TETRAGON_METRICS=http://127.0.0.1:2112/metrics
OMETSUKE_DOCKER=unix:///var/run/docker.sock
OMETSUKE_MCP=true
```

Enabling Docker (`-docker unix:///var/run/docker.sock`) resolves container names/images and read-only overlay diffs (`image.added_files`); set `-docker off` to avoid granting Docker socket access. See [language-models.md](language-models.md) for LLM/judge protocols and UTC daily spend limits, and [alerts.md](alerts.md) for Webhook, Email, Telegram, Slack, PagerDuty, Syslog, and OTLP delivery.

## 4. Day-2 security workflows

- **Command Palette (`Cmd+K` / `Ctrl+K`):** Press `Cmd+K` (macOS) or `Ctrl+K` (Linux/Windows) from any screen to jump directly across console sections, switch the active remote fleet node scope (`?node=`), or toggle dark, light, and system themes without touching the mouse.

### Curated TracingPolicies, Starter Packs & Kernel Hardening

- Open **Policies → Policy catalog** (`/policies/load?catalog=1`) to browse **116 curated monitor-first TracingPolicies** across **8 categories** (`Kernel hardening`, `Network`, `Credentials`, `Escape`, `Execution`, `Persistence`, `Integrity`, `AI agents`) and **7 starter packs**, all validated on Linux 6.12 + Tetragon v1.8.0.
- Use **Starter policy packs** to seal and load a curated baseline bundle in watch mode with one operator seal, and use the **Allowlist binary** tuner to prepend fail-closed `matchBinaries` (`In` + `NoPost`) selectors for noisy legitimate binaries without touching YAML by hand.
- Open **Kernel hardening** (`/policies/hardening`) to inspect live host **CIS/KSPP sysctl & LSM posture** alongside the 24 kernel hardening controls.
- Switching any eligible policy to `enforce` always requires verifying its live watch load, typing the exact policy name, and recording an operator seal and reason. After a Tetragon reconnect, Ometsuke restores managed policies in `monitor` mode and audits the reconciliation.

### Live Observatories, Memory Forensics & DFIR Hunting

- **Kernel live (`/kernel-live`):** Monitor Ring 0 kernel threads, Ring 3 processes, loaded kernel modules, and active Tetragon eBPF bridges in real time. Click any user-space process to jump straight to **Memory forensics**.
- **Firewall live (`/protection/egress/live`):** Track live workload-to-destination flows through the eBPF firewall verdict gate (`BLOCKED`, `FLAGGED`, `OBSERVED`, `ALLOWED`), inspect exposed vs. loopback listening sockets, and pivot to **Firewall** (`/protection/egress`) to configure workload allowlists. [Workload egress](workload-egress.md)
- **Memory forensics (`/memory`):** Scan every Ring 3 process for W^X (`RWX`) pages, fileless `memfd` mappings, anonymous/deleted executables, executable SHA-256 digests, open FDs, and container host-namespace sharing; export JSON or Markdown IR dossiers.
- **DFIR sweep (`/forensics`):** Audit kernel taint bits, hidden-PID rootkit cross-view, persistence vectors, SUID/GTFOBins binaries, persistent baseline **Drift Diff**, **Binary FIM & OverlayFS**, **DNS tunneling correlation**, persistent **IOC watchlists** (STIX 2.1 / CSV / JSON bulk import + live ingestion matching), and **SHA-256 audit hash-chain verification**; export **JSON**, **Markdown IR**, **STIX 2.1**, **SARIF 2.1.0**, or a deterministic **`.tar.gz` evidence bundle** (optionally Ed25519-signed via `OMETSUKE_SIGNING_KEY`).
- **Incident timeline (`/threats/timeline`) & Threat signals (`/threats`):** Follow correlated MITRE ATT&CK kill chains per workload and draft monitor-first policies directly from observed evidence. [Threat investigation](threat-investigation.md)

### Decision Graphs, Cases & Sealed Actions

- Browse **18 decision graphs** (built-in `exec-in-container` + **17 curated catalog templates** at `/graphs/catalog`), compare candidate revisions on recorded events (`/graphs/compare`), or edit and hot-reload YAML revisions under a seal (`/graphs/editor`). [Decision graphs](decision-graph.md)
- Review waiting cases in **Decisions** (`/decisions`), ask evidence-cited questions with **AI help**, and execute explicitly confirmed host actions (`freeze-process` / non-destructive `SIGSTOP`, `kill-process`, `pause-container`, `isolate-container`) via `/actions/execute` (PID 1 and kernel threads are refused; `pause-container` falls back to CRI `containerd`/`CRI-O` via `-cri` when Docker is absent).

### Telemetry, Retention & Audit Integrity

- **Prometheus `/metrics`:** Opt-in loopback exposition via `-metrics-expose` (`OMETSUKE_METRICS_EXPOSE=true`) reporting ledger volume, open cases, alert counts, Tetragon loss counters, daily UTC AI spend, and audit-chain status.
- **Ledger retention & cold archiving:** Set `-retention-days 30` (`OMETSUKE_RETENTION_DAYS`) to prune expired entries automatically into `0600` gzipped NDJSON archives under `<data>/archives/`, or run `ometsuke prune-ledger -data /var/lib/ometsuke -days 30` on demand.
- **Scheduled DFIR drift monitor:** Enable `-dfir-interval 15m` (`OMETSUKE_DFIR_INTERVAL`) to store periodic DFIR & hardening baselines in SQLite and audit any persistence, SUID, kernel-module, or taint drift.
- **Offline audit verification:** Run `ometsuke verify-audit -data /var/lib/ometsuke` (or call `GET /api/v1/audit/verify`) to validate the full SHA-256 audit log hash chain.

## 5. MCP server for AI agents

MCP is off by default. Start Ometsuke with `-mcp` (or `OMETSUKE_MCP=true`) to serve **28 tools** (**26 strictly read-only inspection, fleet, AI-agent guard, governance & DFIR tools** + **2 audited non-enforcing proposal tools**, `policy_propose` and `case_recommend`) on the loopback listener at `/mcp`. Bridge stdio clients with:

```sh
ometsuke mcp-stdio -server http://127.0.0.1:7070/mcp
```

MCP clients never receive the console mutation token, cannot seal cases, and cannot load or enforce kernel policies.
