import type { ConsoleClient } from '../api/client'
import type { components } from '../api/generated/schema'

type S = components['schemas']

const POLICIES: S['CatalogPolicy'][] = [
  {
    id: 'anomalous-egress',
    name: 'ometsuke-anomalous-egress',
    title: 'Anomalous egress',
    category: 'network',
    summary: 'Observes outbound TCP connections started by executables under /tmp, /var/tmp or /dev/shm.',
    mode: 'monitor',
    yaml: 'apiVersion: cilium.io/v1alpha1\nkind: TracingPolicy\nmetadata:\n  name: ometsuke-anomalous-egress\nspec:\n  options:\n    - name: policy-mode\n      value: monitor\n  kprobes:\n    - call: tcp_connect\n      syscall: false\n',
  },
  {
    id: 'container-escape',
    name: 'ometsuke-container-escape',
    title: 'Container escape vectors',
    category: 'escape',
    summary: 'Observes file opens on container runtime sockets, kernel core_pattern and host cron tables.',
    mode: 'monitor',
    yaml: 'apiVersion: cilium.io/v1alpha1\nkind: TracingPolicy\nmetadata:\n  name: ometsuke-container-escape\nspec:\n  options:\n    - name: policy-mode\n      value: monitor\n  kprobes:\n    - call: security_file_open\n      syscall: false\n',
  },
  {
    id: 'credential-theft',
    name: 'ometsuke-credential-theft',
    title: 'Credential file access',
    category: 'credentials',
    summary: 'Observes reads of /etc/shadow, /etc/gshadow, root SSH keys and Kubernetes service account tokens.',
    mode: 'monitor',
    yaml: 'apiVersion: cilium.io/v1alpha1\nkind: TracingPolicy\nmetadata:\n  name: ometsuke-credential-theft\nspec:\n  options:\n    - name: policy-mode\n      value: monitor\n  kprobes:\n    - call: security_file_open\n      syscall: false\n',
  },
  {
    id: 'crypto-miner',
    name: 'ometsuke-crypto-miner',
    title: 'Crypto-mining stratum ports',
    category: 'network',
    summary: 'Observes outbound TCP connections to common mining pool ports (3333, 4444, 5555, 14433, 14444).',
    mode: 'monitor',
    yaml: 'apiVersion: cilium.io/v1alpha1\nkind: TracingPolicy\nmetadata:\n  name: ometsuke-crypto-miner\nspec:\n  options:\n    - name: policy-mode\n      value: monitor\n  kprobes:\n    - call: tcp_connect\n      syscall: false\n',
  },
  {
    id: 'kh-sysctl-kernel-write',
    name: 'ometsuke-kh-sysctl-kernel-write',
    title: 'Runtime /proc/sys/kernel writes',
    category: 'kernel-hardening',
    summary: 'Observes writes under /proc/sys/kernel (kptr_restrict, yama, dmesg_restrict, unprivileged_bpf_disabled, sysrq).',
    mode: 'monitor',
    yaml: 'apiVersion: cilium.io/v1alpha1\nkind: TracingPolicy\nmetadata:\n  name: ometsuke-kh-sysctl-kernel-write\nspec:\n  options:\n    - name: policy-mode\n      value: monitor\n  kprobes:\n    - call: security_file_permission\n      syscall: false\n',
  },
  {
    id: 'reverse-shell',
    name: 'ometsuke-reverse-shell',
    title: 'Reverse shell connections',
    category: 'network',
    summary: 'Observes outbound TCP connections opened by shells, Python or network relay utilities.',
    mode: 'monitor',
    yaml: 'apiVersion: cilium.io/v1alpha1\nkind: TracingPolicy\nmetadata:\n  name: ometsuke-reverse-shell\nspec:\n  options:\n    - name: policy-mode\n      value: monitor\n  kprobes:\n    - call: tcp_connect\n      syscall: false\n',
  },
]

const PACKS: S['CatalogPack'][] = [
  {
    id: 'kernel-hardening-baseline',
    title: 'Kernel Hardening Baseline',
    category: 'kernel-hardening',
    summary: 'Monitors runtime kernel sysctl writes, eBPF program loads and KASLR leaks.',
    policy_ids: ['kh-sysctl-kernel-write'],
  },
  {
    id: 'c2-reverse-shell-watch',
    title: 'C2 & Reverse Shell Watch',
    category: 'network',
    summary: 'Monitors egress from temporary paths, reverse shells and Stratum mining ports.',
    policy_ids: ['anomalous-egress', 'reverse-shell', 'crypto-miner'],
  },
]

const GRAPHS: S['CatalogGraph'][] = [
  {
    id: 'anomalous-egress',
    name: 'anomalous-egress',
    title: 'Anomalous egress',
    summary: 'Detects temporary binaries or suspected crypto miners opening outbound TCP connections.',
    revision: 1,
    required_policies: ['anomalous-egress', 'crypto-miner'],
    mitre_techniques: ['T1071', 'T1496'],
    yaml: 'graph: anomalous-egress\nrevision: 1\nabout: Detects temporary binaries or suspected crypto miners opening outbound TCP connections.\n',
  },
  {
    id: 'container-escape',
    name: 'container-escape',
    title: 'Container escape',
    summary: 'Detects container processes accessing host escape vectors such as docker.sock or core_pattern.',
    revision: 1,
    required_policies: ['container-escape'],
    mitre_techniques: ['T1611'],
    yaml: 'graph: container-escape\nrevision: 1\nabout: Detects container processes accessing host escape vectors such as docker.sock or core_pattern.\n',
  },
  {
    id: 'credential-theft',
    name: 'credential-theft',
    title: 'Credential theft',
    summary: 'Detects reads of system shadow files, SSH keys, or Kubernetes service account tokens.',
    revision: 1,
    required_policies: ['credential-theft'],
    mitre_techniques: ['T1552.001', 'T1003.008'],
    yaml: 'graph: credential-theft\nrevision: 1\nabout: Detects reads of system shadow files, SSH keys, or Kubernetes service account tokens.\n',
  },
  {
    id: 'reverse-shell',
    name: 'reverse-shell',
    title: 'Reverse shell',
    summary: 'Detects interactive shells or network relays opening outbound TCP connections from a workload.',
    revision: 1,
    required_policies: ['reverse-shell'],
    mitre_techniques: ['T1059.004'],
    yaml: 'graph: reverse-shell\nrevision: 1\nabout: Detects interactive shells or network relays opening outbound TCP connections from a workload.\n',
  },
]

export const fixturePosture: S['KernelPostureReport'] = {
  hardened: 2,
  exposed: 1,
  unavailable: 0,
  score: 67,
  checks: [
    {
      key: 'kernel.kptr_restrict',
      title: 'Hide kernel symbol pointers (KASLR)',
      category: 'Memory & KASLR',
      current: '0',
      recommended: '>= 1 (strict: 2)',
      status: 'exposed',
      remediation: 'sudo sysctl -w kernel.kptr_restrict=2',
      related_policy: 'kh-kallsyms-leak',
    },
    {
      key: 'kernel.unprivileged_bpf_disabled',
      title: 'Disable unprivileged eBPF syscall',
      category: 'eBPF & modules',
      current: '1',
      recommended: '>= 1',
      status: 'hardened',
      remediation: 'sudo sysctl -w kernel.unprivileged_bpf_disabled=1',
      related_policy: 'bpf-program-load',
    },
    {
      key: 'fs.protected_symlinks',
      title: 'Protect sticky directories against symlink attacks',
      category: 'Filesystem',
      current: '1',
      recommended: '1',
      status: 'hardened',
      remediation: 'sudo sysctl -w fs.protected_symlinks=1',
      related_policy: 'kh-sysctl-vm-fs-write',
    },
  ],
}

export const fixtureTimeline: S['IncidentTimelineList'] = {
  scanned: 11,
  stories: [
    {
      id: 'container:9c41d07be2a1f3c5d8e0b7a6c4f2e1d',
      scope: 'checkout-worker',
      scope_kind: 'container',
      node: 'lab-vm-01',
      container_id: '9c41d07be2a1f3c5d8e0b7a6c4f2e1d',
      severity: 'critical',
      first_at: '2026-11-29T14:00:00Z',
      last_at: '2026-11-29T14:00:12Z',
      tactics: ['Execution', 'Credential Access', 'Command and Control'],
      techniques: ['T1105', 'T1003.008', 'T1059.004'],
      events: [
        {
          entry_id: 'entry-01',
          at: '2026-11-29T14:00:00Z',
          binary: '/tmp/.x/worker',
          hook: 'exec',
          policy: '',
          target: '',
          technique_id: 'T1105',
          technique: 'Ingress Tool Transfer (Writable Path Exec)',
          tactic: 'Execution',
          summary: 'Executed binary placed in world-writable directory',
        },
        {
          entry_id: 'entry-02',
          at: '2026-11-29T14:00:06Z',
          binary: '/usr/bin/cat',
          hook: 'security_file_open',
          policy: 'ometsuke-credential-theft',
          target: '/etc/shadow',
          technique_id: 'T1003.008',
          technique: 'OS Credential Dumping (/etc/shadow)',
          tactic: 'Credential Access',
          summary: 'Opened protected system password database',
        },
      ],
      markdown_report: '# Ometsuke Incident Timeline: checkout-worker (container)\n',
    },
  ],
}

export function fixtureCatalog(): ConsoleClient['catalog'] {
  return {
    policies: () => Promise.resolve(POLICIES.map((p) => ({ ...p }))),
    packs: () => Promise.resolve(PACKS.map((p) => ({ ...p, policy_ids: [...p.policy_ids] }))),
    loadPack: (id) => Promise.resolve({ pack_id: id, loaded: ['ometsuke-kh-sysctl-kernel-write'], skipped: [], failed: [] }),
    allowlistDraft: (req) =>
      Promise.resolve({
        yaml: `# allowlisted ${req.binary}\n${req.yaml}`,
        added_binary: req.binary,
        note: `Prepended fail-closed matchBinaries In + NoPost allowlist for ${req.binary}.`,
      }),
    graphs: () => Promise.resolve(GRAPHS.map((g) => ({ ...g }))),
  }
}
