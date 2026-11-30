export interface BuyerPersona {
  id: string
  role: string
  badge: string
  headline: string
  pain: string
  outcome: string
  proofs: { metric: string; label: string }[]
  deliverables: string[]
  ctaLabel: string
  ctaHref: string
}

export const BUYER_PERSONAS: BuyerPersona[] = [
  {
    id: 'ciso',
    role: 'CISO & Risk Leaders',
    badge: 'NIS2 · DORA · EU AI Act',
    headline: 'Prove runtime control to boards and auditors — without cloud EDR lock-in.',
    pain:
      'Regulators now demand cryptographic proof of human oversight, tamper-evident logs, and post-quantum readiness. Proprietary black-box EDRs cannot prove what happened in Ring 0 or guarantee an AI playbook will not take down production.',
    outcome:
      'Ometsuke ships auditable Four-Eyes approvals, SHA-256 WORM archives, and 6 TLC-verified TLA+ proofs in a self-hosted Apache-2.0 binary you fully own.',
    proofs: [
      { metric: '5', label: 'Frameworks mapped live' },
      { metric: '1.93M', label: 'Formal states verified' },
      { metric: '0', label: 'Unapproved auto-kills' },
    ],
    deliverables: [
      'Ed25519-signed compliance posture reports for NIS2, DORA, EU AI Act, SOC 2 & ISO 27001',
      'Scheduled S3 Object Lock (COMPLIANCE) WORM archival with offline verify-audit CLI',
      'Dual-operator WebCrypto P-256 / Ed25519 seals with replay-proof SQLite CAS',
    ],
    ctaLabel: 'Map your compliance pilot →',
    ctaHref: '#enterprise-pilot',
  },
  {
    id: 'platform',
    role: 'VP Platform & SRE',
    badge: 'Zero Lockouts · 0 Open Ports',
    headline: 'Roll out eBPF runtime security without risking a Friday-night kernel outage.',
    pain:
      'Security agents fail when they open inbound ports, break systemd/sshd/kubelet with over-aggressive blocks, or demand fragile kernel modules across mixed Linux fleets.',
    outcome:
      'Deploy one static Go binary over outbound-only Post-Quantum Reverse RPC, preview 168-hour blast radius before enforcing, and rely on an automatic Dead-Man’s Switch.',
    proofs: [
      { metric: '0', label: 'Inbound ports on hosts' },
      { metric: '168h', label: 'Blast radius preview' },
      { metric: '60s', label: 'Dead-man auto-revert' },
    ],
    deliverables: [
      'Monitor-first canary rollouts (1–100%) refusing unsealed enforce transitions',
      'Automated lockout hazard detection for systemd, sshd, containerd, and kubelet',
      'Air-gap offline Linux tarballs, verified Helm charts, and ArgoCD/Flux GitOps bundles',
    ],
    ctaLabel: 'Estimate your fleet rollout →',
    ctaHref: '#enterprise-pilot',
  },
  {
    id: 'ai-sec',
    role: 'AI Security & DevSecOps',
    badge: 'Ring 0 AI-Agent Guard',
    headline: 'Let engineering ship coding agents and MCP servers safely in production.',
    pain:
      'Claude Code, Cursor, Codex, and custom MCP runners execute real shells near SSH keys, cloud credentials, Docker sockets, and GPU weights. Prompt guardrails fail the moment an untrusted repo injects instructions.',
    outcome:
      'Ometsuke detects AI runtimes automatically in Ring 0, enforces an 8-policy AI guard pack, freezes rogue processes in RAM via SIGSTOP, and exposes 28 strictly bounded MCP tools.',
    proofs: [
      { metric: '8', label: 'AI guard eBPF policies' },
      { metric: '28', label: 'MCP tools (0 kill)' },
      { metric: 'SIGSTOP', label: 'Forensic RAM freeze' },
    ],
    deliverables: [
      'Automatic Ring 0 discovery for Claude Code, Codex, Cursor, Ollama, vLLM & MCP servers',
      'Hostile-data printable() sanitization and prompt-injection screening before LLM calls',
      'Calibrated probability judges (jev / Liquid AI) with daily UTC spend caps',
    ],
    ctaLabel: 'Test the AI Ring 0 gate ↓',
    ctaHref: '#four-eyes-lab',
  },
]
