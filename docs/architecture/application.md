# Architecture: application

Application use cases coordinate domain rules through interfaces declared in `internal/app/api.go` (driving) and `internal/app/port` (driven). No package under `internal/app` imports any adapter or bootstrap package. [Architecture overview](README.md)

## Driven ports (`internal/app/port`)

| Port | Responsibility |
|---|---|
| `EventSource`, `AgentDialer`, `Agent` | Live gRPC or replay event streaming, connection metadata, and supervisor lifecycle |
| `PolicyGateway`, `PolicySchema` | Live Tetragon policy reads/writes, pinned v1.8.0 JSON schema validation, and monitor-mode preparation |
| `ContainerDirectory`, `LossMeter`, `HostProbe` | Read-only Docker container metadata + overlay diffs, Tetragon Prometheus loss metrics, host kernel/BTF probe |
| `ExpressionEngine`, `Predicate`, `Screener` | Bounded CEL compilation/evaluation and event prompt-injection screening |
| `Judge`, `Explainer` | Pinned probability judge (`noul`) and structured LLM explainer with token usage reporting |
| `EgressTargets`, `EgressKernel` | Systemd/container cgroup v2 target discovery and local outbound TCP egress attachment |
| `AlertDelivery` | Pluggable background notification dispatch across webhook, SMTP, Telegram, Slack, PagerDuty, Syslog, and OTLP |
| `ResponseExecutor` | Operator-sealed host response execution (kill process, isolate container) |
| `Publisher`, `UnitOfWork`, `Repos` | Post-commit event fan-out and transactional persistence (entries, processes, containers, policies, cases, audits, alerts, egress, fleet, proposals, budget) |

Every storage and external port shares one canonical in-memory fake and contract test suite under `internal/app/port/porttest` so fakes and production adapters verify identical semantics (including rollback, cancellation, and nesting rules).

## Use cases (`internal/app/*`)

| Package | Coordination scope |
|---|---|
| `ingest`, `live`, `view` | Batched event persistence, container enrichment, live SSE fan-out, ledger queries, process trees, and density windows |
| `agent`, `healths` | Supervised Tetragon reconnects, saved socket recovery, 15s loss sampling, and host capability reporting |
| `decide`, `cases`, `assist` | Graph settlement and walks (`read`/`judged`/`investigated`/`check`/`action`), comparative replay, live graph edits, case explanations/Q&A/seals, and contextual AI help |
| `policies`, `proposals` | Schema-validated watch loads, sealed mode switches, reconnect monitor-mode reconciliation, autonomous watch profiles, and non-enforcing agent drafts/recommendations |
| `alerts`, `actions` | Ingestion-time anomaly detection, persistent alert outbox with per-channel receipts, and sealed response execution |
| `egresscontrol`, `fleet` | Human-reviewed cgroup v2 workload allowlists/trials and multi-host fleet node registration + watch-policy sync |
| `audits`, `spend`, `settings`, `bench` | Append-only audit queries/NDJSON export, UTC daily spend reservations, credential provenance, and Section 7 benchmarks |

## Composition root (`internal/bootstrap`)

`internal/bootstrap` resolves configuration in strict precedence (**CLI flags > environment variables > `0600` config file**), verifies directory/file permissions (`0700` data dir, `0600` SQLite/secrets/operator link), acquires the exclusive data-directory lock, wires all adapters to ports, and orchestrates clean shutdown (draining ingest, evaluation, explanation, and alert workers before closing SQLite). [Runtime behaviour](runtime.md)
