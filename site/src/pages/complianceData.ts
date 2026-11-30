export interface ComplianceFramework {
  id: string
  name: string
  scope: string
  badge: string
  summary: string
  controls: { code: string; title: string; evidence: string }[]
  artifacts: string[]
}

export const COMPLIANCE_FRAMEWORKS: ComplianceFramework[] = [
  {
    id: 'nis2',
    name: 'EU NIS2',
    scope: 'Art. 21 · Risk Management & Incident Reporting',
    badge: 'Essential & Important Entities',
    summary:
      'Continuous Ring 0 anomaly detection, cryptographic operator approvals, immutable SHA-256 audit chains, and 24-hour early-warning incident timelines.',
    controls: [
      {
        code: 'Art. 21(2)(a)',
        title: 'Runtime security & supply-chain monitoring',
        evidence: '116 monitor-first Tetragon TracingPolicies + 18 versioned CEL decision graphs.',
      },
      {
        code: 'Art. 21(2)(b)',
        title: 'Incident handling & forensic preservation',
        evidence: 'Non-destructive SIGSTOP process freeze, VMA/FD forensics, STIX 2.1 / SARIF exports.',
      },
      {
        code: 'Art. 21(2)(h)',
        title: 'Modern cryptography & zero-trust fleet',
        evidence: 'Hybrid Post-Quantum TLS 1.3 (X25519MLKEM768) + ML-DSA-65 + Ed25519 node identity.',
      },
    ],
    artifacts: ['Ed25519-signed posture JSON/Markdown', 'S3 Object Lock COMPLIANCE WORM archive', 'MITRE ATT&CK timeline'],
  },
  {
    id: 'dora',
    name: 'EU DORA',
    scope: 'ICT Operational Resilience & Change Control',
    badge: 'Financial Entities',
    summary:
      'Blast-radius analysis before enforcement, dead-man’s-switch auto-rollback to monitor mode, and dual-person Four-Eyes cryptographic seals.',
    controls: [
      {
        code: 'Art. 9',
        title: 'Protection, prevention & lockout safety',
        evidence: 'Blast Radius Preview checks systemd/sshd/kubelet hazards; Agent Dead-Man’s Switch reverts on hub loss.',
      },
      {
        code: 'Art. 10',
        title: 'Cross-host lateral movement detection',
        evidence: '15-minute cross-node SSH/TCP correlation surfaced on Isometric Fleet Map & fleet_lateral_movement.',
      },
      {
        code: 'Art. 11',
        title: 'Tamper-evident recovery & auditability',
        evidence: 'SHA-256 hash-chained SQLite WAL ledger with offline verify-audit CLI and WORM retention.',
      },
    ],
    artifacts: ['Four-Eyes WebCrypto P-256 cosign proofs', 'GitOps ArgoCD/Flux/Kustomize bundle', 'Offline verify-audit report'],
  },
  {
    id: 'eu-ai-act',
    name: 'EU AI Act',
    scope: 'Art. 14 Human Oversight & High-Risk AI Guardrails',
    badge: 'Autonomous AI Agents',
    summary:
      'Enforces real human-in-the-loop oversight in Ring 0 so autonomous coding agents, MCP runners, and LLM runtimes can never execute unapproved containment.',
    controls: [
      {
        code: 'Art. 14',
        title: 'Effective human oversight & stop authority',
        evidence: 'Zero auto-enforce proven across 1,367,937 TLC states; human seals required for every enforce/freeze.',
      },
      {
        code: 'Art. 12',
        title: 'Automatic record-keeping & explainability',
        evidence: 'Evidence-cited LLM Q&A, UTC spend caps, prompt-injection screening, and immutable audit chain.',
      },
      {
        code: 'Art. 15',
        title: 'Robustness against indirect prompt injection',
        evidence: '8 ai-agent-runtime-guard eBPF policies + printable() untrusted-data framing on all 28 MCP tools.',
      },
    ],
    artifacts: ['AI-Agent Ring 0 risk inventory (/api/v1/ai-agents)', 'Calibrated judge decision trace', 'ZeroAutoEnforce.tla proof'],
  },
  {
    id: 'soc2',
    name: 'SOC 2 Type II',
    scope: 'CC6 Logical Access · CC7 System Operations',
    badge: 'Trust Services Criteria',
    summary:
      'Multi-tenant cluster-scoped OIDC RBAC, separation of duties through Four-Eyes approvals, and continuous host hardening verification.',
    controls: [
      {
        code: 'CC6.1 / CC6.3',
        title: 'Least-privilege multi-tenant isolation',
        evidence: 'Cluster-scoped OIDC/static RBAC; cross-tenant Reverse RPC calls rejected with 403 Forbidden.',
      },
      {
        code: 'CC7.2',
        title: 'Continuous anomaly & kernel monitoring',
        evidence: 'Live Ring 0 event ledger, Binary FIM, OverlayFS drift, and CIS/KSPP kernel sysctl audit.',
      },
      {
        code: 'CC8.1',
        title: 'Authorized, auditable policy changes',
        evidence: 'Monitor-first canary rollouts (1–100%), Policy Studio eBPF safety linter, GitOps SHA-256 bundles.',
      },
    ],
    artifacts: ['Signed compliance export (/api/v1/compliance/export)', 'RBAC & audit trail archive', 'Air-gap SHA256SUMS tarball'],
  },
  {
    id: 'iso27001',
    name: 'ISO/IEC 27001:2022',
    scope: 'Annex A.8 Technical Controls & Logging',
    badge: 'ISMS Alignment',
    summary:
      'Single static Go binary, zero third-party cloud lock-in, air-gap offline deployment bundles, and cryptographic log integrity.',
    controls: [
      {
        code: 'A.8.15',
        title: 'Protected, tamper-evident logging',
        evidence: 'Hash-chained audit ledger (AuditHashChain.tla) + pure-stdlib AWS SigV4 S3 Object Lock WORM push.',
      },
      {
        code: 'A.8.16',
        title: 'Monitoring activities across Linux fleets',
        evidence: 'Outbound-only Reverse Live RPC across unlimited Debian/Ubuntu/RHEL/K8s nodes with 0 open ports.',
      },
      {
        code: 'A.8.24',
        title: 'Use of strong cryptography',
        evidence: 'NIST FIPS 203/204 hybrid PQ suite (ML-KEM-768 + ML-DSA-65) with monotonic key rotation.',
      },
    ],
    artifacts: ['Air-gap offline Linux bundle (amd64/arm64)', 'Helm chart verified against Go CLI flags', 'WORM compliance tarball'],
  },
]
