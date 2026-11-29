import type { ScenarioDef } from './scenarioTypes'

export const SCENARIOS_PART_3: ScenarioDef[] = [
  {
    id: 'workload-egress-seal',
    shortTitle: 'Workload Egress Firewall',
    title: 'Workload Egress Firewall: cgroup v2 Observation → Allowlist Seal → Kernel Refusal',
    tagline: 'Watch per-workload outbound TCP learning turn into a human-sealed Ring 0 egress boundary with instant rollback.',
    audience: 'Cloud & Kubernetes Platform Engineers',
    docRoute: '/docs/workload-egress',
    docLabel: 'Workload Egress guide',
    steps: [
      {
        index: 1,
        label: 'Ring 3 Egress',
        title: 'Container initiates approved API call & unauthorized C2 TCP',
        summary:
          'A production microservice container opens outbound HTTPS to its expected payment gateway alongside a rogue outbound TCP connection to an unknown external IP.',
        whyItMatters:
          'Prompt or app-layer HTTP proxies are trivially bypassed by raw sockets, compiled binaries, or child shells spawned inside the container.',
        activeNodes: ['ring3'],
        fromNode: 'ring3',
        toNode: 'ring3',
        packetLabel: 'RAW TCP CONNECT',
        tone: 'warning',
        artifactTitle: 'Observed workload outbound sockets',
        artifactCode: `workload: payments-api (cgroup: /docker/94c1a8...)
  tcp -> 54.187.205.235:443   (known payment gateway)
  tcp -> 198.51.100.99:3333   (unexpected external C2)`,
        codeRef: 'internal/adapter/workload/',
      },
      {
        index: 2,
        label: 'cgroup Observe',
        title: 'Tetragon observes per-cgroup TCP flows in monitor mode',
        summary:
          'Ometsuke attaches a cgroup-scoped Tetragon TracingPolicy in observe mode first, attributing every outbound socket at Ring 0 without disrupting live production connections.',
        whyItMatters:
          'Monitor-first observation produces ground-truth workload dependency maps before any packet or socket is ever refused.',
        activeNodes: ['ring3', 'ebpf'],
        fromNode: 'ring3',
        toNode: 'ebpf',
        packetLabel: 'CGROUP V2 eBPF PROBE',
        tone: 'live',
        artifactTitle: 'Ring 0 cgroup v2 flow observation',
        artifactCode: `policy:   egress-observe-payments-api (mode: monitor)
hook:     tcp_connect / security_socket_connect
cgroup:   /sys/fs/cgroup/system.slice/docker-94c1a8.scope
observed: 2 distinct dst tuples (0 connections blocked)`,
        codeRef: 'internal/adapter/egresskernel/',
      },
      {
        index: 3,
        label: 'Allowlist Synth',
        title: 'Hub correlates flows & drafts minimal egress allowlist',
        summary:
          'Signed flow telemetry reaches the hub over PQ TLS 1.3. Firewall Live classifies destinations by risk and prepares a versioned allowlist draft scoped strictly to payments-api.',
        whyItMatters:
          'Operators review exact observed CIDRs and ports instead of guessing brittle hand-written iptables rules.',
        activeNodes: ['ebpf', 'pqtunnel', 'engine'],
        fromNode: 'ebpf',
        toNode: 'engine',
        packetLabel: 'PQ TELEMETRY → DRAFT',
        tone: 'live',
        artifactTitle: 'Synthesized egress allowlist revision',
        artifactCode: `workload: payments-api  (revision: 3)
allow:
  - cidr: 54.187.205.235/32  port: 443  (verified)
flagged_unapproved:
  - dst:  198.51.100.99:3333            (excluded)`,
        codeRef: 'internal/app/egress/',
      },
      {
        index: 4,
        label: 'Seal Gate',
        title: 'Enforce transition pauses at the Human Seal Gate',
        summary:
          'Even after anomalous egress is flagged, Ometsuke refuses to switch the workload policy to enforce automatically. The draft awaits an explicit human seal with live load proof.',
        whyItMatters:
          'Prevents false-positive self-DoS on mission-critical microservices while keeping an auditable trail of every approval.',
        activeNodes: ['engine'],
        fromNode: 'engine',
        toNode: 'seal',
        packetLabel: 'AWAITING HUMAN SEAL',
        tone: 'warning',
        blockedGate: 'seal',
        artifactTitle: 'Unsealed enforce request rejected',
        artifactCode: `transition: monitor -> enforce (payments-api)
gate:       BLOCKED (explicit human seal + reason required)
proof:      current loaded revision == 3 verified
auto_block: DISABLED by architectural invariant`,
        codeRef: 'internal/app/policies/mode.go',
      },
      {
        index: 5,
        label: 'Kernel Refusal',
        title: 'Sealed allowlist blocks rogue egress & preserves rollback',
        summary:
          'Once sealed by the operator, Tetragon enforces the allowlist in Ring 0: unexpected destinations return EPERM immediately while approved 443 traffic flows untouched, with 1-click revert.',
        whyItMatters:
          'Deterministic kernel-level containment with instant operator rollback and a verifiable SHA-256 audit row.',
        activeNodes: ['seal', 'ebpf'],
        fromNode: 'seal',
        toNode: 'ebpf',
        packetLabel: 'EPERM ENFORCE + ROLLBACK',
        tone: 'success',
        artifactTitle: 'Enforced egress outcome & audit proof',
        artifactCode: `54.187.205.235:443  -> ALLOWED (matched allowlist rev 3)
198.51.100.99:3333  -> REFUSED (Ring 0 Override -EPERM)
audit: ActEgressEnforce sealed · 1-click observe rollback ready`,
        codeRef: 'e2e/lab_workload_egress_test.go',
      },
    ],
  },
  {
    id: 'cel-alert-pipeline',
    shortTitle: 'CEL Graphs & Alerts',
    title: 'Deterministic CEL Decision Graph → Calibrated Judge → Signed Alert Outbox',
    tagline: 'See how noisy kernel streams become high-precision cases and reliable multi-channel alerts under strict UTC budgets.',
    audience: 'Detection Engineering & SecOps Teams',
    docRoute: '/docs/decision-graph',
    docLabel: 'Decision Graphs guide',
    steps: [
      {
        index: 1,
        label: 'Ledger Ingest',
        title: 'Ring 0 kernel event commits to append-only SQLite WAL',
        summary:
          'Tetragon emits a ptrace / privilege-escalation event over Unix gRPC. Ometsuke normalizes untrusted strings through printable() and persists entry #ev-9084 into WAL SQLite.',
        whyItMatters:
          'Durability comes first: even if external judges or webhook receivers are down, zero kernel evidence is ever lost.',
        activeNodes: ['ebpf', 'pqtunnel'],
        fromNode: 'ebpf',
        toNode: 'pqtunnel',
        packetLabel: 'WAL LEDGER #ev-9084',
        tone: 'live',
        artifactTitle: 'Immutable SQLite WAL ledger row',
        artifactCode: `entry_id:  #ev-9084  (node: prod-eu-01)
hook:      security_ptrace_access_check
binary:    /tmp/.cache/helper -> target pid 1 (systemd)
sanitized: printable() applied before storage & UI`,
        codeRef: 'internal/adapter/sqlite/ledger.go',
      },
      {
        index: 2,
        label: 'Bounded CEL',
        title: 'Versioned YAML graph evaluates deterministic CEL predicates',
        summary:
          'The built-in decision graph runs fast, bounded CEL read expressions (<1ms) to eliminate known-good debuggers and isolate genuinely suspicious process transitions.',
        whyItMatters:
          'Deterministic CEL filters out 98%+ of benign noise locally at zero API cost and sub-millisecond latency.',
        activeNodes: ['pqtunnel', 'engine'],
        fromNode: 'pqtunnel',
        toNode: 'engine',
        packetLabel: 'CEL PREDICATE 0.09ms',
        tone: 'live',
        artifactTitle: 'Deterministic graph route evaluation',
        artifactCode: `graph:      process-injection.yaml (rev 2, MITRE T1055)
enter_when: event.hook == "security_ptrace_access_check"
step[0]:    !binary.startsWith("/usr/bin/gdb") -> true (0.09ms)
route:      escalate to calibrated judge step`,
        codeRef: 'internal/domain/graph/eval.go',
      },
      {
        index: 3,
        label: 'Judge + Budget',
        title: 'Pinned probability judge scores risk under UTC spend cap',
        summary:
          'Only escalated candidates call the pinned judge (jev or Liquid AI). Before dispatch, the budget ledger verifies UTC daily spend; the judge returns calibrated p = 0.89.',
        whyItMatters:
          'Strict daily USD caps prevent runaway cloud bills during event storms, with explicit deterministic fallback behavior.',
        activeNodes: ['engine'],
        fromNode: 'engine',
        toNode: 'engine',
        packetLabel: 'JUDGE p=0.89 · $0.14/$5',
        tone: 'warning',
        artifactTitle: 'Calibrated judge & budget accounting',
        artifactCode: `provider:   pinned judge (timeout: 2500ms)
probability: p = 0.89  (no <= 0.25 | uncertain | yes >= 0.80)
utc_budget: $0.14 / $5.00 daily cap (fallback: queue-human)
outcome:    OPEN CASE #0422 · trigger alert rule "critical-t1055"`,
        codeRef: 'internal/app/budget/',
      },
      {
        index: 4,
        label: 'Signed Outbox',
        title: 'Alert rule writes durable retryable job to SQLite outbox',
        summary:
          'During ingestion, matching alert rules atomically enqueue redacted payloads into the persistent SQLite outbox with HMAC-SHA256 signatures and exponential backoff.',
        whyItMatters:
          'Decouples hot-path kernel ingestion from slow external APIs so Slack or PagerDuty outages never stall eBPF collection.',
        activeNodes: ['engine', 'pqtunnel'],
        fromNode: 'engine',
        toNode: 'pqtunnel',
        packetLabel: 'HMAC-SHA256 OUTBOX',
        tone: 'live',
        artifactTitle: 'Durable SQLite alert outbox record',
        artifactCode: `delivery_id: alrt_019c8e21
rule:        critical-t1055 (dedup_window: 5m)
signature:   X-Ometsuke-Signature: sha256=9c41f0...82b1
state:       pending -> backoff 2s / 8s / 32s (max 5 attempts)`,
        codeRef: 'internal/app/alerts/',
      },
      {
        index: 5,
        label: 'Notify & Seal',
        title: 'Multi-channel SIEM delivery routes to human case desk',
        summary:
          'The background worker delivers redacted alerts to Webhook, Slack, PagerDuty, Email, Telegram, Syslog, and OTLP with direct deep-links to Case #0422 for human sealing.',
        whyItMatters:
          'SecOps receives instant, zero-secret-leak notifications across existing tooling while keeping every enforcement seal human-owned.',
        activeNodes: ['engine', 'seal'],
        fromNode: 'engine',
        toNode: 'seal',
        packetLabel: 'SIEM / SLACK → HUMAN SEAL',
        tone: 'success',
        artifactTitle: 'Multi-channel notification & case handoff',
        artifactCode: `delivered:
  - webhook / OTLP   200 OK (41ms, HMAC verified)
  - slack / pagerduty 200 OK (118ms, secrets redacted)
handoff:   Case #0422 awaiting human approval seal`,
        codeRef: 'internal/adapter/notifier/',
      },
    ],
  },
]
