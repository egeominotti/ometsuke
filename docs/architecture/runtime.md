# Architecture: runtime

How Ometsuke processes events, enforces human seals, isolates DFIR reads, and handles failures at runtime. [Architecture overview](README.md)

## 1. Event ingestion and decision pipeline

1. **Decode:** Live Tetragon gRPC or replay JSONL feeds `tetragonmap.Entry`, deriving domain entries, severity, and observation gaps.
2. **Enrich & store:** `ingest` resolves Docker container metadata (and read-only overlay diffs when available), writes entries/processes in bounded SQLite WAL batches (by size or every 100 ms), triggers background alert rules, and fans out live entries over SSE.
3. **Evaluate:** Matching entries enter a bounded evaluation queue (2 workers, 10,000 admission slots) and settle before `decision.Walk` evaluates `read`, `judged`, `investigated`, `check`, and `action` steps over a single bounded evidence snapshot.
4. **Explain:** Terminal `action` steps open a waiting case and audit record in one transaction. When an LLM is configured, background workers generate evidence-cited explanations and validate every citation against the entries actually sent.

## 2. Human-sealed control plane

- **No automatic enforcement.** Judges, LLMs, and MCP agents have no code path to kill processes, isolate containers, or switch a TracingPolicy to `enforce`.
- **Policy lifecycle:** Loading a policy validates it against Tetragon's pinned v1.8.0 schema, rewrites it into `monitor` mode, seals the load, and binds the verified hash to the active socket/session/policy ID. Switching to `enforce` requires matching that verified binding, re-typing the policy name, and recording an operator seal and reason.
- **Graph edits & host actions:** Saving a graph revision (`/graphs/editor`) writes `0600` YAML and hot-reloads active evaluators under an audit seal. Sealed response actions (`/actions/execute`) verify explicit target confirmation, refuse PID 1 and kernel threads, and record the outcome in the append-only audit log.

## 3. Live observatories and DFIR read boundaries

- **Kernel & Firewall live (`/kernel-live`, `/protection/egress/live`):** Combine live Linux `/proc` process trees, `/proc/modules`, `/proc/net/{tcp,tcp6,udp}` listening/established sockets, egress workload status, and recent Tetragon eBPF hooks. Server-side accepted halves of local listening ports are deduplicated so outbound flow topologies stay clear.
- **Memory forensics (`/memory`) & Host DFIR sweep (`/forensics`):** Inspect strictly read-only metadata (`/proc/<pid>/{maps,smaps_rollup,status,fd,ns,exe}`, `/proc/sys/kernel/tainted`, cron/systemd/`ld.so.preload`/SUID paths, and `/root/.ssh/authorized_keys` key counts/types). Raw `/proc/<pid>/mem` contents and SSH private keys are **never** read. Cross-UID `/proc/<pid>/maps` and `/proc/<pid>/fd` access can be enabled without root via the optional systemd drop-in (`CAP_SYS_PTRACE` and `CAP_DAC_READ_SEARCH`). [Forensics guide](../forensics.md)

## 4. Concurrency and storage bounds

- **SQLite WAL bounding:** One writer connection and four `query_only` readers keep API reads near ~1 ms p95 during heavy ingest. When `-wal` reaches 16 MB, a short read-gated `wal_checkpoint(TRUNCATE)` bounds WAL growth (~22 MB under 300,000-event ingest with 8 concurrent readers).
- **SSE back-pressure:** Each live browser viewer receives a bounded buffer; slow consumers are cleanly reset and instructed to reload so they never stall Tetragon ingestion.
- **Health & budget:** Health samples Tetragon loss counters every 15 seconds (30-day retention). Model and judge calls share one UTC daily spend meter with reservations and per-call usage tracking.

## 5. Security model

- **Network & auth boundary:** Loopback-only by default (`Host` check rejects foreign hosts with 403). Mutations require same-origin checks (`Origin` + `Sec-Fetch-Site`), JSON body ≤ 1 MiB, and constant-time verification of the per-run `Ometsuke-Token` (printed once to stderr or `0600` `operator.url`). Multi-host deployments enable `-auth-mode=oidc|token` with TLS, `-allowed-hosts`, and `viewer`/`operator`/`admin` RBAC. [Fleet & Auth](../fleet-and-auth.md)
- **Strict browser CSP:** Every HTTP response sets `Content-Security-Policy` (`'self'` only, zero inline scripts or styles, self-hosted fonts, `frame-ancestors 'none'`), `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, and `Cache-Control: no-store` on `/api`. Radix overlays run non-modal (`modal={false}`) so no inline `<style>` is ever injected.
- **Hostile event text:** All event-derived text renders via `printable()` (`dangerouslySetInnerHTML` is banned by ESLint) and is redacted, bounded, screened, and fenced as data before reaching any LLM, judge, or MCP client.
- **MCP boundary:** Opt-in at `/mcp` (28 tools: 26 read-only tools + 2 non-enforcing proposal tools, including `fleet_nodes`, governance/AI-guard inspection, and optional `node_id` remote PQ RPC inspection). Rejects foreign hosts and cross-site origins, never receives the console mutation token, and cannot alter kernel policies or seal cases.
- **Data at rest & audit chain:** Data directories default to `0700`; SQLite databases, WAL files, cold ledger archives (`.jsonl.gz`), saved graphs, config files, and `operator.url` are `0600`, protected by an exclusive directory lock. Every audit row chains `SHA-256(prev_hash || canonical_fields)`, verifiable online (`GET /api/v1/audit/verify`) and offline (`ometsuke verify-audit`).

## 6. Failure behaviour

| Failure | Runtime behaviour |
|---|---|
| Tetragon restarts or socket disappears | Supervisor reports `reconnecting` (1–30s backoff); ledger remains queryable; on reconnect `policies.Reconcile` restores absent managed policies in `monitor` mode and audits them |
| Invalid `-tetragon-filter` | Refused immediately at startup with exact correction details (exit 1) |
| Judge unavailable or daily budget exhausted | Routes follow their declared `uncertain` branch (or close under `record` fallback); never auto-enforces |
| Missing `/proc` maps/FD capabilities | Memory forensics degrades gracefully to accessible PIDs and `/proc/<pid>/status`, surfacing an operator notice |
| Tetragon refuses a sealed mode switch | Refusal is recorded in the audit log; verified read-back mode remains authoritative |
