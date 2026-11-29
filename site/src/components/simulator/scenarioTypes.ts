export type StageNodeId = 'ring3' | 'ebpf' | 'pqtunnel' | 'engine' | 'seal'

export type StepTone = 'critical' | 'danger' | 'warning' | 'live' | 'success'

export interface ScenarioStep {
  index: number
  label: string
  title: string
  summary: string
  whyItMatters: string
  activeNodes: StageNodeId[]
  fromNode: StageNodeId
  toNode: StageNodeId
  packetLabel: string
  tone: StepTone
  blockedGate?: StageNodeId
  artifactTitle: string
  artifactCode: string
  codeRef: string
}

export interface ScenarioDef {
  id:
    | 'ai-prompt-injection'
    | 'pq-reverse-rpc'
    | 'fileless-dfir'
    | 'mcp-read-only'
    | 'workload-egress-seal'
    | 'cel-alert-pipeline'
  shortTitle: string
  title: string
  tagline: string
  audience: string
  docRoute: string
  docLabel: string
  steps: ScenarioStep[]
}
