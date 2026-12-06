import { RESEARCH_DOCS } from './manifest-research.ts'

export type SectionIconKey = 'watch' | 'decision' | 'enforce' | 'record' | 'settings'

export interface DocEntry {
  slug: string
  title: string
  summary: string
  source: string
  section: string
  icon: SectionIconKey
  badge?: string
  screenshots?: { base: string; caption: string }[]
}

export interface NavSection {
  id: string
  label: string
  icon: SectionIconKey
  items: { slug: string; title: string; badge?: string }[]
}

const CORE_DOCS: DocEntry[] = [
  {
    slug: 'installation',
    title: 'Installation & Quickstart',
    summary: 'User-local installation and launching the isolated synthetic ometsuke demo on Linux or macOS.',
    source: 'docs/installation.md',
    section: 'Start & Operations',
    icon: 'watch',
    screenshots: [{ base: 'overview', caption: 'Console overview with live event density, open cases, and policy standing' }],
  },
  {
    slug: 'operations',
    title: 'Operations Guide',
    summary: 'Running beside Tetragon on Linux, socket group isolation, SSH loopback access, starter packs, and MCP.',
    source: 'docs/operations.md',
    section: 'Start & Operations',
    icon: 'watch',
    screenshots: [{ base: 'health', caption: 'Kernel probe capabilities and Tetragon event pipeline health gauges' }],
  },
  {
    slug: 'systemd',
    title: 'Hardened Systemd Service',
    summary: 'Non-root systemd deployment with minimal optional read-only forensics capabilities.',
    source: 'docs/systemd.md',
    section: 'Start & Operations',
    icon: 'watch',
  },
  {
    slug: 'development-compose',
    title: 'Local Development Stack',
    summary: 'Isolated Compose environment with synthetic Tetragon replay and local alert receivers.',
    source: 'docs/development-compose.md',
    section: 'Start & Operations',
    icon: 'watch',
  },
  {
    slug: 'backup-recovery',
    title: 'Backup & Recovery',
    summary: 'Hot 0600 SQLite ledger backups with ometsuke backup-ledger and recovery verification.',
    source: 'docs/backup-recovery.md',
    section: 'Start & Operations',
    icon: 'watch',
  },
  {
    slug: 'forensics',
    title: 'Forensics, Memory & IOC Hunting',
    summary: 'Kernel live, Firewall live, per-process VMA/FD/NS memory analyzer, Host DFIR sweep, IOC hunter, and STIX/SARIF exports.',
    source: 'docs/forensics.md',
    section: 'Forensics & Defense',
    icon: 'record',
    badge: 'DFIR',
    screenshots: [
      { base: 'kernel-live', caption: 'Kernel live 3-zone topology: Ring 3 user space, eBPF hook bridges, and Ring 0 kthreadd' },
      { base: 'memory', caption: 'Per-process Memory forensics with VMA address bands, RAM composition, and executable SHA-256' },
      { base: 'forensics', caption: 'Host DFIR sweep radar, kernel taint decoder, persistence hunters, and STIX 2.1 / SARIF exports' },
    ],
  },
  {
    slug: 'threat-investigation',
    title: 'Threat Investigation',
    summary: 'Correlating ledger observations into MITRE ATT&CK kill chains and sealing targeted watch policies.',
    source: 'docs/threat-investigation.md',
    section: 'Forensics & Defense',
    icon: 'record',
    screenshots: [
      { base: 'timeline', caption: 'Chronological MITRE ATT&CK incident timeline with Markdown and JSON export' },
      { base: 'threats', caption: 'Correlated threat signals with locally drafted TracingPolicy proposals' },
    ],
  },
  {
    slug: 'workload-egress',
    title: 'Workload Egress Firewall',
    summary: 'Per-workload outbound TCP observation, cgroup v2 allowlist sealing, Firewall live, and recovery.',
    source: 'docs/workload-egress.md',
    section: 'Forensics & Defense',
    icon: 'enforce',
    screenshots: [{ base: 'firewall-live', caption: 'Firewall live 3-zone topology: workloads, eBPF gates, and destination risk classes' }],
  },
  {
    slug: 'autonomous-protection',
    title: 'Autonomous Protection',
    summary: 'Delegated directory watching, positive-evidence proposals, and immediate human revocation.',
    source: 'docs/autonomous-protection.md',
    section: 'Forensics & Defense',
    icon: 'enforce',
    screenshots: [{ base: 'hardening', caption: 'CIS/KSPP host sysctl and LSM kernel hardening posture audit' }],
  },
  {
    slug: 'ai-agent-guard',
    title: 'AI-Agent Ring 0 Guard',
    summary: 'Automatic Ring 0 discovery for Claude, Codex, Cursor, Ollama and MCP runtimes with 8 curated AI guard policies.',
    source: 'docs/ai-agent-guard.md',
    section: 'Forensics & Defense',
    icon: 'enforce',
    badge: 'AI',
  },
  {
    slug: 'enterprise-governance',
    title: 'Governance, Four-Eyes & Compliance',
    summary: 'Cross-node lateral movement, monitor-first canary rollouts, Two-Person cryptographic seals, NIS2/DORA/AI Act evidence, GitOps and WORM archives.',
    source: 'docs/enterprise-governance.md',
    section: 'Decisions, AI & Fleet',
    icon: 'settings',
    badge: 'GOV',
  },
  {
    slug: 'decision-graph',
    title: 'Decision Graphs & Judges',
    summary: 'Versioned YAML graphs with bounded CEL predicates, probability gauges, 18 decision graphs (17 catalog + built-in), and replay diff.',
    source: 'docs/decision-graph.md',
    section: 'Decisions, AI & Fleet',
    icon: 'decision',
    screenshots: [
      { base: 'graphs', caption: 'Decision graph route with diamond predicates and probability thresholds' },
      { base: 'case', caption: 'Case desk showing route, probability gauge, evidence rail, and human approval seal' },
    ],
  },
  {
    slug: 'language-models',
    title: 'Language Models & Budgets',
    summary: 'Anthropic, OpenAI, Gemini, and Ollama providers, untrusted-data framing, and UTC daily spend caps.',
    source: 'docs/language-models.md',
    section: 'Decisions, AI & Fleet',
    icon: 'decision',
    screenshots: [{ base: 'model-usage', caption: 'UTC daily model spend tracking and provider budget accounting' }],
  },
  {
    slug: 'alerts',
    title: 'Alerts & Notification Routing',
    summary: 'Ingestion anomaly rules and background outbox delivery across Webhook, Email, Telegram, Slack, PagerDuty, Syslog, and OTLP.',
    source: 'docs/alerts.md',
    section: 'Decisions, AI & Fleet',
    icon: 'decision',
    screenshots: [{ base: 'alert', caption: 'Alert rules and background notification delivery outbox' }],
  },
  {
    slug: 'fleet-and-auth',
    title: 'Fleet Hub & OIDC RBAC',
    summary: 'Multi-host fleet aggregation, Kubernetes Helm deployment, OIDC (PKCE + JWKS), and bearer token roles.',
    source: 'docs/fleet-and-auth.md',
    section: 'Decisions, AI & Fleet',
    icon: 'settings',
  },
  {
    slug: 'architecture/overview',
    title: 'Architecture Overview',
    summary: 'Four-layer clean architecture, inward dependency rules, and architectural test invariants.',
    source: 'docs/architecture/README.md',
    section: 'Architecture & Security',
    icon: 'settings',
  },
  {
    slug: 'architecture/domain',
    title: 'Domain Layer',
    summary: 'Pure Go business rules: ledger, policies, CEL graphs, memory maps, DFIR sweep, IOC hunter, and hardening.',
    source: 'docs/architecture/domain.md',
    section: 'Architecture & Security',
    icon: 'settings',
  },
  {
    slug: 'architecture/application',
    title: 'Application Layer',
    summary: 'Use-case orchestration, port interfaces, policy lifecycle, alerts, cases, and spend accounting.',
    source: 'docs/architecture/application.md',
    section: 'Architecture & Security',
    icon: 'settings',
  },
  {
    slug: 'architecture/adapters',
    title: 'Adapters Layer',
    summary: 'Tetragon gRPC, replay, SQLite WAL storage, Linux procfs/hostinfo, HTTP API, 28-tool MCP server, and web embed.',
    source: 'docs/architecture/adapters.md',
    section: 'Architecture & Security',
    icon: 'settings',
  },
  {
    slug: 'architecture/runtime',
    title: 'Runtime & Security Model',
    summary: 'Loopback-only binding, mutation tokens, human-sealed mode transitions, CSP, and prompt-injection defense.',
    source: 'docs/architecture/runtime.md',
    section: 'Architecture & Security',
    icon: 'settings',
  },
  {
    slug: 'architecture/quality',
    title: 'Quality & Single Sources',
    summary: 'Single source of truth matrix, 300-line invariant, contract suites, visual identity checks, and CI gates.',
    source: 'docs/architecture/quality.md',
    section: 'Architecture & Security',
    icon: 'settings',
  },
  {
    slug: 'product-requirements',
    title: 'Product Requirements',
    summary: 'Product goals, requirements traceability, operator guarantees, and explicit non-goals.',
    source: 'docs/product-requirements.md',
    section: 'Architecture & Security',
    icon: 'settings',
  },
  {
    slug: 'design',
    title: 'Design Language',
    summary: 'Four-cornered geometry, signal palette, custom typography, icons, and accessibility bar.',
    source: 'docs/design/README.md',
    section: 'Architecture & Security',
    icon: 'settings',
  },
  {
    slug: 'security',
    title: 'Security Policy',
    summary: 'Trust boundaries, Tetragon socket threat model, zero auto-enforcement, and vulnerability disclosure.',
    source: 'SECURITY.md',
    section: 'Architecture & Security',
    icon: 'enforce',
  },
  {
    slug: 'formal-verification',
    title: 'Formal Verification (TLA+ / TLC)',
    summary: '6 exhaustive TLA+ formal specifications verified with TLC 2.19 across 1,936,802 states (Four-Eyes, Zero Auto-Enforce, PQ Fleet, Reverse RPC, Audit Chain).',
    source: 'docs/formal-verification.md',
    section: 'Architecture & Security',
    icon: 'enforce',
    badge: 'TLA+',
  },
]

export const DOCS_MANIFEST: DocEntry[] = [...CORE_DOCS, ...RESEARCH_DOCS]

export function buildNavSections(): NavSection[] {
  const bySection = new Map<string, NavSection>()
  for (const doc of DOCS_MANIFEST) {
    let sec = bySection.get(doc.section)
    if (!sec) {
      sec = {
        id: doc.section.toLowerCase().replace(/[^a-z0-9]+/g, '-'),
        label: doc.section,
        icon: doc.icon,
        items: [],
      }
      bySection.set(doc.section, sec)
    }
    sec.items.push({ slug: doc.slug, title: doc.title, badge: doc.badge })
  }
  return [...bySection.values()]
}
