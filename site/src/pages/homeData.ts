import { DecisionIcon, EnforceIcon, RecordIcon, WatchIcon } from '@/generated/icons'

export const QUICKSTART_TABS = [
  {
    id: 'pq-fleet',
    label: 'PQ Fleet (1-Click)',
    note: 'Enrolls any Linux host into a Post-Quantum Zero-Trust hub (TLS 1.3 X25519MLKEM768 + ML-DSA-65 + HPKE), verifies binary SHA-256, and grants live setfacl Tetragon access with zero inbound ports.',
    code: `# On any Debian, Ubuntu, RHEL or Rocky Linux server:
curl -fsSL 'https://hub.example.internal:7070/api/v1/fleet/install.sh?token=omk_enr_...&cluster=prod-eu' | sudo sh`,
  },
  {
    id: 'replay',
    label: 'Replay (macOS/Linux)',
    note: 'Runs the embedded console against recorded Tetragon events on macOS or Linux. No root required.',
    code: `git clone https://github.com/egeominotti/ometsuke.git
cd ometsuke
go run ./cmd/ometsuke -replay testdata/recordings/lab-docker-exec.jsonl -mcp`,
  },
  {
    id: 'linux',
    label: 'Linux + Tetragon',
    note: 'Connects to Tetragon over its Unix gRPC socket and opens a loopback-only desk with a per-run mutation token.',
    code: `ometsuke \\
  -tetragon unix:///var/run/tetragon/tetragon.sock \\
  -listen 127.0.0.1:7070 \\
  -data /var/lib/ometsuke \\
  -mcp`,
  },
  {
    id: 'systemd',
    label: 'Systemd + DFIR',
    note: 'Runs as a dedicated non-root user with read-only /proc inspection capabilities for cross-UID VMA and FD forensics.',
    code: `sudo install -m 0644 deploy/systemd/ometsuke.service /etc/systemd/system/
sudo install -Dm 0644 deploy/systemd/ometsuke-forensics.conf \\
  /etc/systemd/system/ometsuke.service.d/forensics.conf
sudo systemctl daemon-reload && sudo systemctl enable --now ometsuke`,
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
    title: 'SQLite WAL + SSE',
    body: 'Bounded local ledger stores process lineage, container context, and audit trail, streaming live updates over SSE.',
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
    title: 'Human approval only',
    body: 'Operators review evidence, export STIX/SARIF/Markdown, and seal every enforce transition with proof of load.',
    tone: 'success' as const,
  },
] as const

export const PILLARS = [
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
    to: '/docs/workload-egress',
    icon: EnforceIcon,
    tag: 'Monitor-First · Human Seal',
    title: 'Sealed Policies & Egress Firewall',
    text: 'Start every policy in monitor mode, prove kernel attachment on real probes, and require an explicit human seal and proof of current managed load before switching any policy to enforce.',
  },
  {
    to: '/reference/mcp',
    icon: WatchIcon,
    tag: '23 Tools · Untrusted Framing',
    title: 'Agent-Ready Read-Only MCP',
    text: 'Expose 21 read-only telemetry, fleet and DFIR tools plus 2 audited non-enforcing proposal tools over loopback HTTP or stdio bridge, wrapped with strict untrusted-data boundaries.',
  },
] as const
