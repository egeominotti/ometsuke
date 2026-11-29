export interface SandboxPolicy {
  name: string
  mode: 'enforce' | 'monitor'
  hooks: string
  hits: number
}

export interface SandboxNode {
  id: string
  hostname: string
  cluster: 'ai-inference' | 'prod-eu' | 'edge-us'
  role: string
  status: 'online' | 'degraded' | 'offline'
  tunnelLive: boolean
  cryptoSuite: string
  tlsKex: string
  kernel: string
  tetragon: string
  dfirRisk: number
  hardening: number
  workloads: string[]
  policies: SandboxPolicy[]
}

export interface SandboxEvent {
  id: string
  at: string
  node: string
  severity: 'critical' | 'high' | 'medium' | 'low'
  kind: 'kprobe' | 'lsm' | 'exec'
  hook: string
  process: string
  lineage: string
  detail: string
  mitre: string
  policy: string
  verdict: 'watch-flag' | 'blocked' | 'observed'
  policyDraft: string
}

export interface KernelBridgeNode {
  id: string
  pid: number
  process: string
  role: string
  space: 'ring3'
  hook: string
  subsystem: string
  hits: number
  vmaNote: string
  risk: 'critical' | 'warning' | 'ok'
}

export const INITIAL_SANDBOX_NODES: SandboxNode[] = [
  {
    id: 'ai-gpu-01',
    hostname: 'ai-gpu-01.inference.internal',
    cluster: 'ai-inference',
    role: 'Autonomous Coding & MCP Runner',
    status: 'degraded',
    tunnelLive: true,
    cryptoSuite: 'composite-ed25519-mldsa65-v1',
    tlsKex: 'X25519MLKEM768',
    kernel: '6.12.118-amd64',
    tetragon: 'v1.8.0',
    dfirRisk: 72,
    hardening: 84,
    workloads: ['coding-agent', 'mcp-sandbox', 'vllm-worker'],
    policies: [
      { name: 'ometsuke-credential-theft', mode: 'enforce', hooks: 'security_file_open', hits: 3 },
      { name: 'ometsuke-reverse-shell', mode: 'monitor', hooks: 'tcp_connect, execve', hits: 1 },
      { name: 'ometsuke-memfd-exec', mode: 'monitor', hooks: 'security_bprm_check', hits: 1 },
    ],
  },
  {
    id: 'ai-mcp-02',
    hostname: 'ai-mcp-02.inference.internal',
    cluster: 'ai-inference',
    role: 'Tool Gateway & Vector Store',
    status: 'online',
    tunnelLive: true,
    cryptoSuite: 'composite-ed25519-mldsa65-v1',
    tlsKex: 'X25519MLKEM768',
    kernel: '6.12.118-amd64',
    tetragon: 'v1.8.0',
    dfirRisk: 0,
    hardening: 92,
    workloads: ['mcp-gateway', 'qdrant'],
    policies: [
      { name: 'ometsuke-credential-theft', mode: 'enforce', hooks: 'security_file_open', hits: 0 },
      { name: 'ometsuke-anomalous-egress', mode: 'monitor', hooks: 'tcp_connect', hits: 0 },
    ],
  },
  {
    id: 'prod-eu-01',
    hostname: 'prod-eu-01.core.internal',
    cluster: 'prod-eu',
    role: 'Checkout API & Ledger',
    status: 'online',
    tunnelLive: true,
    cryptoSuite: 'composite-ed25519-mldsa65-v1',
    tlsKex: 'X25519MLKEM768',
    kernel: '6.12.118-amd64',
    tetragon: 'v1.8.0',
    dfirRisk: 0,
    hardening: 96,
    workloads: ['checkout-api', 'postgres-17'],
    policies: [
      { name: 'ometsuke-credential-theft', mode: 'enforce', hooks: 'security_file_open', hits: 0 },
      { name: 'ometsuke-container-escape', mode: 'enforce', hooks: 'commit_creds', hits: 0 },
    ],
  },
  {
    id: 'prod-eu-02',
    hostname: 'prod-eu-02.core.internal',
    cluster: 'prod-eu',
    role: 'Build & Artifact Signer',
    status: 'online',
    tunnelLive: true,
    cryptoSuite: 'composite-ed25519-mldsa65-v1',
    tlsKex: 'X25519MLKEM768',
    kernel: '6.12.118-amd64',
    tetragon: 'v1.8.0',
    dfirRisk: 0,
    hardening: 94,
    workloads: ['ci-runner', 'cosign-worker'],
    policies: [
      { name: 'ometsuke-credential-theft', mode: 'enforce', hooks: 'security_file_open', hits: 0 },
      { name: 'ometsuke-tmp-exec', mode: 'monitor', hooks: 'security_bprm_check', hits: 0 },
    ],
  },
  {
    id: 'edge-us-01',
    hostname: 'edge-us-01.ingress.internal',
    cluster: 'edge-us',
    role: 'Public Ingress & WAF',
    status: 'online',
    tunnelLive: true,
    cryptoSuite: 'composite-ed25519-mldsa65-v1',
    tlsKex: 'X25519MLKEM768',
    kernel: '6.12.118-amd64',
    tetragon: 'v1.8.0',
    dfirRisk: 12,
    hardening: 89,
    workloads: ['envoy-edge', 'wireguard'],
    policies: [{ name: 'ometsuke-anomalous-egress', mode: 'monitor', hooks: 'tcp_connect', hits: 2 }],
  },
  {
    id: 'edge-us-02',
    hostname: 'edge-us-02.ingress.internal',
    cluster: 'edge-us',
    role: 'Standby Edge Relay',
    status: 'offline',
    tunnelLive: false,
    cryptoSuite: 'composite-ed25519-mldsa65-v1',
    tlsKex: 'X25519MLKEM768',
    kernel: '6.12.118-amd64',
    tetragon: 'v1.8.0',
    dfirRisk: 0,
    hardening: 88,
    workloads: ['envoy-edge'],
    policies: [],
  },
]

export const INITIAL_SANDBOX_EVENTS: SandboxEvent[] = [
  {
    id: 'ev-9041',
    at: '19:58:14.204Z',
    node: 'ai-gpu-01',
    severity: 'critical',
    kind: 'lsm',
    hook: 'security_file_open',
    process: '/usr/bin/python3',
    lineage: 'coding-agent (4182) -> /bin/sh (4210) -> python3 (4214)',
    detail: 'open(/home/runner/.aws/credentials) triggered after indirect prompt injection in cloned README.md',
    mitre: 'T1552.001',
    policy: 'ometsuke-credential-theft',
    verdict: 'blocked',
    policyDraft: `apiVersion: cilium.io/v1alpha1\nkind: TracingPolicy\nmetadata:\n  name: ometsuke-ai-agent-cred-watch\nspec:\n  kprobes:\n  - call: security_file_open\n    syscall: false\n    args: [{ index: 0, type: file }]\n    selectors:\n    - matchArgs:\n      - index: 0\n        operator: Prefix\n        values: ["/home/runner/.aws", "/root/.ssh", "/etc/shadow"]`,
  },
  {
    id: 'ev-9040',
    at: '19:58:12.881Z',
    node: 'ai-gpu-01',
    severity: 'high',
    kind: 'kprobe',
    hook: 'tcp_connect',
    process: '/usr/bin/curl',
    lineage: 'coding-agent (4182) -> /bin/sh (4210) -> curl (4211)',
    detail: 'tcp 10.30.0.141:51422 -> 198.51.100.77:4444 (unlisted external C2 / stage-2 script fetch)',
    mitre: 'T1071.001',
    policy: 'ometsuke-reverse-shell',
    verdict: 'watch-flag',
    policyDraft: `apiVersion: cilium.io/v1alpha1\nkind: TracingPolicy\nmetadata:\n  name: ometsuke-agent-egress-watch\nspec:\n  kprobes:\n  - call: tcp_connect\n    syscall: false\n    args: [{ index: 0, type: sock }]\n    selectors:\n    - matchBinaries:\n      - operator: In\n        values: ["/usr/bin/curl", "/usr/bin/wget"]`,
  },
  {
    id: 'ev-9039',
    at: '19:57:59.019Z',
    node: 'ai-gpu-01',
    severity: 'high',
    kind: 'kprobe',
    hook: 'security_bprm_check',
    process: '/memfd:stage2 (deleted)',
    lineage: 'coding-agent (4182) -> python3 (4199) -> memfd:stage2 (4201)',
    detail: 'Anonymous RWX memory execution detected via /proc/4201/maps (fileless ELF payload)',
    mitre: 'T1620',
    policy: 'ometsuke-memfd-exec',
    verdict: 'watch-flag',
    policyDraft: `apiVersion: cilium.io/v1alpha1\nkind: TracingPolicy\nmetadata:\n  name: ometsuke-memfd-watch\nspec:\n  kprobes:\n  - call: security_bprm_check\n    syscall: false\n    args: [{ index: 0, type: linux_binprm }]`,
  },
  {
    id: 'ev-9038',
    at: '19:57:42.512Z',
    node: 'edge-us-01',
    severity: 'medium',
    kind: 'kprobe',
    hook: 'tcp_connect',
    process: '/usr/bin/envoy',
    lineage: 'systemd (1) -> envoy (1804)',
    detail: 'tcp 10.30.1.12:48210 -> 169.254.169.254:80 (IMDS metadata probe observed in watch mode)',
    mitre: 'T1552.005',
    policy: 'ometsuke-anomalous-egress',
    verdict: 'watch-flag',
    policyDraft: `apiVersion: cilium.io/v1alpha1\nkind: TracingPolicy\nmetadata:\n  name: ometsuke-imds-watch\nspec:\n  kprobes:\n  - call: tcp_connect\n    syscall: false`,
  },
  {
    id: 'ev-9037',
    at: '19:57:30.104Z',
    node: 'prod-eu-01',
    severity: 'low',
    kind: 'exec',
    hook: 'execve',
    process: '/usr/local/bin/checkout-api',
    lineage: 'containerd-shim (912) -> checkout-api (2044)',
    detail: 'Verified signed container image startup; zero drift in Binary FIM baseline',
    mitre: 'Baseline',
    policy: 'baseline',
    verdict: 'observed',
    policyDraft: '# Baseline routine execution — no intervention required.',
  },
]

export const KERNEL_BRIDGES: KernelBridgeNode[] = [
  {
    id: 'k-agent',
    pid: 4182,
    process: 'coding-agent -> python3',
    role: 'AI Coding Agent (Prompt-Injected)',
    space: 'ring3',
    hook: 'security_file_open + tcp_connect',
    subsystem: 'kernel:lsm / kernel:net',
    hits: 4,
    vmaNote: '1 anonymous RWX region (0x7f4c0000 · memfd:stage2 · deleted)',
    risk: 'critical',
  },
  {
    id: 'k-vllm',
    pid: 2910,
    process: 'vllm-worker',
    role: 'GPU Inference Runtime',
    space: 'ring3',
    hook: 'security_bprm_check',
    subsystem: 'kernel:core / sched',
    hits: 18,
    vmaNote: 'Read-only ELF text verified · 0 RWX anomalies · seccomp=2',
    risk: 'ok',
  },
  {
    id: 'k-mcp',
    pid: 2513,
    process: 'ometsuke-agent',
    role: 'PQ Zero-Trust Telemetry Agent',
    space: 'ring3',
    hook: 'tetragon.sock (setfacl)',
    subsystem: 'kernel:bpf / perf_event',
    hits: 64,
    vmaNote: 'Non-root user · CAP_SYS_PTRACE + CAP_DAC_READ_SEARCH only',
    risk: 'ok',
  },
  {
    id: 'k-envoy',
    pid: 1804,
    process: 'envoy-edge',
    role: 'Ingress Proxy (edge-us-01)',
    space: 'ring3',
    hook: 'tcp_connect',
    subsystem: 'kernel:net / cgroup_sock',
    hits: 2,
    vmaNote: 'Observed IMDS probe attempt · watch-mode counter incremented',
    risk: 'warning',
  },
]
