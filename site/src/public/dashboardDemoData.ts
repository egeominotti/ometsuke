export type HostStatus = 'healthy' | 'alert' | 'frozen'

export interface DemoHost {
  id: string
  name: string
  role: string
  environment: string
  status: HostStatus
  activeRules: number
  aiTools: string[]
  lastCheck: string
  summary: string
}

export interface DemoEvent {
  id: string
  time: string
  hostId: string
  hostName: string
  category: 'ai' | 'network' | 'system'
  severity: 'info' | 'warning' | 'critical'
  workload: string
  summary: string
  detail: string
  status: 'watching' | 'flagged' | 'frozen'
}

export const INITIAL_HOSTS: DemoHost[] = [
  {
    id: 'dev-ai-01',
    name: 'dev-ai-01',
    role: 'AI Coding Agents',
    environment: 'Startup Dev Server',
    status: 'alert',
    activeRules: 12,
    aiTools: ['Coding Assistant', 'Automation Runner'],
    lastCheck: '2s ago',
    summary: 'Flagged an unexpected outbound shell launched by an AI assistant. Waiting for human review.',
  },
  {
    id: 'app-prod-01',
    name: 'app-prod-01',
    role: 'Web App & API',
    environment: 'Single Linux VPS',
    status: 'healthy',
    activeRules: 9,
    aiTools: [],
    lastCheck: '1s ago',
    summary: 'All production processes operating inside baseline. Zero unapproved egress detected.',
  },
  {
    id: 'edge-rpi-gw01',
    name: 'edge-rpi-gw01',
    role: 'IoT Field Gateway',
    environment: 'ARM64 Raspberry Pi · Hub Offloaded',
    status: 'healthy',
    activeRules: 7,
    aiTools: [],
    lastCheck: '2s ago',
    summary: 'Lightweight ARM64 agent streaming outbound only. Heavy correlation, storage, and UI offloaded to central Hub.',
  },
  {
    id: 'k8s-eu-01',
    name: 'k8s-eu-01',
    role: 'Container Cluster',
    environment: 'EU Cloud Region',
    status: 'healthy',
    activeRules: 14,
    aiTools: ['Model Inference Service'],
    lastCheck: '1s ago',
    summary: 'Cluster workloads observed in monitor mode with full cross-host activity correlation.',
  },
]

export const INITIAL_EVENTS: DemoEvent[] = [
  {
    id: 'ev-104',
    time: '14:12:08',
    hostId: 'dev-ai-01',
    hostName: 'dev-ai-01',
    category: 'ai',
    severity: 'critical',
    workload: 'Coding Assistant',
    summary: 'Unexpected shell attempted outbound connection after reading an external repository',
    detail:
      'Observed directly at the operating system level. No automatic kill was triggered so engineering can inspect the evidence and approve a non-destructive process freeze.',
    status: 'flagged',
  },
  {
    id: 'ev-103',
    time: '14:09:41',
    hostId: 'dev-ai-01',
    hostName: 'dev-ai-01',
    category: 'ai',
    severity: 'warning',
    workload: 'Automation Runner',
    summary: 'Read attempt against local cloud credentials outside project directory',
    detail:
      'Flagged in real time while keeping the workspace running. Linked to the active host review for operator sign-off.',
    status: 'flagged',
  },
  {
    id: 'ev-102',
    time: '14:04:19',
    hostId: 'k8s-eu-01',
    hostName: 'k8s-eu-01',
    category: 'network',
    severity: 'info',
    workload: 'Model Inference Service',
    summary: 'Routine outbound TLS connection to approved artifact registry',
    detail: 'Matched expected allowlist baseline. Recorded in the tamper-evident timeline with no action needed.',
    status: 'watching',
  },
  {
    id: 'ev-101',
    time: '13:58:02',
    hostId: 'app-prod-01',
    hostName: 'app-prod-01',
    category: 'system',
    severity: 'info',
    workload: 'API Service',
    summary: 'Post-deployment process launch verified against expected binary baseline',
    detail: 'Clean release rollover confirmed with zero drift or unauthorized file changes.',
    status: 'watching',
  },
]

export const BASE_DENSITY_HEIGHTS = [
  'h-[22%]',
  'h-[28%]',
  'h-[20%]',
  'h-[34%]',
  'h-[26%]',
  'h-[24%]',
  'h-[30%]',
  'h-[22%]',
  'h-[38%]',
  'h-[26%]',
  'h-[84%]',
  'h-[46%]',
] as const
