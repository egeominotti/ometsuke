import { DecisionIcon, EnforceIcon, RecordIcon, WatchIcon } from '@/generated/icons'

export const QUICKSTART_TABS = [
  {
    id: 'install',
    label: 'Install (1 command)',
    note: 'Downloads the latest release for Linux (amd64, arm64) or macOS (arm64), verifies its SHA-256 against checksums.txt, and installs ometsuke into ~/.local/bin without root. Free and open source under the MIT License.',
    code: `curl -fsSL https://raw.githubusercontent.com/egeominotti/ometsuke/main/scripts/get.sh | sh
ometsuke demo`,
  },
  {
    id: 'stack',
    label: 'Linux Stack (root)',
    note: 'Installs Tetragon, Ometsuke and hardened systemd units with the release\u2019s own install-stack.sh, after the same checksum verification. Modes: standalone, hub, agent.',
    code: `curl -fsSL https://raw.githubusercontent.com/egeominotti/ometsuke/main/scripts/get.sh | sudo sh -s -- --stack standalone`,
  },
  {
    id: 'pq-fleet',
    label: 'PQ Fleet (1-Click)',
    note: 'Enrolls any Linux host into a Post-Quantum Zero-Trust hub (TLS 1.3 X25519MLKEM768 + ML-DSA-65 + HPKE), verifies binary SHA-256, and grants live setfacl Tetragon access with zero inbound ports.',
    code: `# On any Debian, Ubuntu, RHEL or Rocky Linux server:
curl -fsSL 'https://hub.example.internal:7070/api/v1/fleet/install.sh?token=omk_enr_...&cluster=prod-eu' | sudo sh`,
  },
  {
    id: 'compose-lab',
    label: 'Compose Lab (9-Stage)',
    note: 'Boots an isolated local enterprise simulation with 3 live Post-Quantum fleet agents, synthetic Tetragon events, 3 local alert receivers, and full 9-stage verification.',
    code: `# Inside the Ometsuke workspace (Docker Compose):
./dev/ctl up && ./dev/ctl simulate-all`,
  },
  {
    id: 'replay',
    label: 'Replay (macOS/Linux)',
    note: 'Runs the embedded console against recorded Tetragon events on macOS or Linux. No root or Linux kernel required.',
    code: `# Run locally with recorded Ring 0 telemetry:
ometsuke -replay testdata/recordings/lab-docker-exec.jsonl -mcp`,
  },
  {
    id: 'linux',
    label: 'Linux + Tetragon',
    note: 'Connects to Tetragon over its Unix gRPC socket and opens a loopback-only desk with a per-run mutation token and optional Four-Eyes enforcement gate.',
    code: `ometsuke \\
  -tetragon unix:///var/run/tetragon/tetragon.sock \\
  -listen 127.0.0.1:7070 \\
  -data /var/lib/ometsuke \\
  -require-four-eyes \\
  -mcp`,
  },
  {
    id: 'airgap',
    label: 'Air-Gap & Systemd',
    note: 'Builds a self-contained zero-internet Linux tarball (static Go binary, 116 policies, 18 graphs, Helm chart, systemd units, SHA256SUMS.txt) and verifies Helm flags.',
    code: `./scripts/build-airgap-bundle.sh amd64
./scripts/verify-helm.sh
./specs/tla/verify.sh`,
  },
] as const

export const GALLERY = [
  { base: 'kernel-live', label: 'Kernel live', caption: '3-zone live Ring 3 -> eBPF hook -> Ring 0 kthreadd topology' },
  { base: 'firewall-live', label: 'Firewall live', caption: 'Per-workload eBPF egress gates, listening sockets, and destination risk classes' },
  { base: 'memory', label: 'Memory forensics', caption: 'Per-process VMA map, RWX / memfd / deleted-exec detector, SHA-256, FDs and 7 namespaces' },
  { base: 'forensics', label: 'DFIR & IOC hunter', caption: '5-pillar host sweep, kernel taint decoder, IOC hunting, and STIX 2.1 / SARIF exports' },
  { base: 'hardening', label: 'Kernel hardening', caption: 'Live CIS/KSPP host sysctl and LSM posture audit with manual remediation commands' },
  { base: 'timeline', label: 'Incident timeline', caption: 'Chronological MITRE ATT&CK kill-chain correlation with Markdown and JSON export' },
  { base: 'case', label: 'Sealed case desk', caption: 'Decision route, probability gauge, evidence rail, and explicit human approval seal' },
  { base: 'overview', label: 'Overview', caption: 'Event density strip, open cases awaiting a person, and policy standing' },
] as const

export const PIPELINE_STAGES = [
  {
    step: '01 · KERNEL',
    title: 'eBPF probes & /proc',
    body: 'Tetragon attaches monitor-first kprobes, LSM hooks, and tracepoints. Ometsuke reads /proc metadata read-only.',
    tone: 'live' as const,
  },
  {
    step: '02 · LEDGER',
    title: 'SQLite WAL + SHA-256',
    body: 'Tamper-evident hash-chained SQLite WAL stores process lineage, container context, and streams updates over SSE.',
    tone: 'info' as const,
  },
  {
    step: '03 · EVALUATE',
    title: 'CEL graph & judge',
    body: 'Versioned YAML graphs run bounded CEL checks and optional calibrated judge scores before opening a case.',
    tone: 'warning' as const,
  },
  {
    step: '04 · SEAL',
    title: 'Four-Eyes human gate',
    body: 'Operators inspect Blast Radius Preview, cosign WebCrypto P-256 / Ed25519 seals, and export WORM / STIX evidence.',
    tone: 'success' as const,
  },
] as const

export function buildPillars(mcpReadOnly: number, mcpProposal: number) {
  const mcpTotal = mcpReadOnly + mcpProposal
  return [
    {
      to: '/docs/forensics',
      icon: RecordIcon,
      tag: 'DFIR · Read-Only',
      title: 'Kernel, Memory & Host Forensics',
      text: 'Inspect Ring 3 to Ring 0 eBPF bridges, process VMA maps for RWX/memfd injection, hidden PIDs, persistence vectors, IOC matches, and STIX 2.1 / SARIF reports without touching /proc/<pid>/mem.',
    },
    {
      to: '/docs/decision-graph',
      icon: DecisionIcon,
      tag: 'CEL · Calibrated Judge',
      title: 'Versioned Decision Graphs',
      text: 'Route runtime events through bounded CEL predicates and pinned probability judges (jev or Liquid AI). Every step records its evidence and threshold; no model can execute an enforcement action.',
    },
    {
      to: '/docs/enterprise-governance',
      icon: EnforceIcon,
      tag: 'Four-Eyes · Dead-Man Switch',
      title: 'Sealed Policies & Egress Firewall',
      text: 'Start every policy in monitor mode, preview 168h blast radius, require optional two-person cryptographic cosign before enforce or SIGSTOP freeze, and auto-revert on hub heartbeat loss.',
    },
    {
      to: '/reference/mcp',
      icon: WatchIcon,
      tag: `${mcpTotal} Tools · Untrusted Framing`,
      title: 'Agent-Ready Read-Only MCP',
      text: `Expose ${mcpReadOnly} read-only telemetry, fleet and DFIR tools plus ${mcpProposal} audited non-enforcing proposal tools over loopback HTTP or stdio bridge, wrapped with strict untrusted-data boundaries.`,
    },
  ] as const
}
