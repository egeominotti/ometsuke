import { heldToken } from './http/api'

const TOKEN_HEADER = 'Ometsuke-Token'

export interface AIAgentObservation {
  id: string
  node: string
  runtime: string
  kind: 'coding-agent' | 'llm-runtime' | 'mcp-server' | 'orchestrator'
  pid: number
  binary: string
  args_preview: string
  container_id?: string
  risk_score: number
  risk_level: 'low' | 'medium' | 'high' | 'critical'
  signals: string[]
  recommended_pack: string
  recommended_policies: string[]
  last_seen: string
}

export interface AIAgentReport {
  generated_at: string
  total_agents: number
  high_risk_agents: number
  recommended_pack: string
  agents: AIAgentObservation[]
}

export interface LateralEdge {
  id: string
  source_node: string
  target_node: string
  protocol: string
  mitre: string
  severity: string
  confidence: number
  evidence_ids: string[]
  summary: string
  observed_at: string
}

export interface LateralReport {
  generated_at: string
  window_sec: number
  edge_count: number
  edges: LateralEdge[]
}

export interface FourEyesApproval {
  id: string
  kind: string
  subject: string
  node_id?: string
  payload_sha256: string
  reason: string
  status: 'pending_second_seal' | 'sealed' | 'consumed' | 'rejected' | 'expired'
  requested_by: string
  requested_at: string
  expires_at: string
  challenge_hex: string
  cosigned_by?: string
  cosigned_at?: string
  cosign_reason?: string
  signature_alg?: string
  verified_crypto: boolean
  consumed_by?: string
  consumed_at?: string
}

export interface ComplianceFramework {
  id: string
  name: string
  score: number
  passed: number
  warned: number
  failed: number
  total: number
}

export interface ComplianceControl {
  id: string
  framework: string
  article: string
  title: string
  status: 'pass' | 'warn' | 'fail'
  evidence: string
  remediation?: string
}

export interface CompliancePosture {
  generated_at: string
  hostname: string
  overall_score: number
  frameworks: ComplianceFramework[]
  controls: ComplianceControl[]
}

export interface GitOpsFile {
  path: string
  sha256: string
  body: string
}

export interface GitOpsBundle {
  generated_at: string
  cluster: string
  namespace: string
  pack_id?: string
  policy_count: number
  files: GitOpsFile[]
}

export interface RolloutResult {
  rolled_out_at: string
  cluster?: string
  mode: string
  canary_percent: number
  eligible_nodes: number
  targeted_nodes: number
  assignments: number
}

export interface WormStatus {
  configured: boolean
  endpoint?: string
  bucket?: string
  region?: string
  lock_mode?: string
  retention_days?: number
  push_count?: number
  last_push_at?: string
  last_object_key?: string
  last_etag?: string
  last_error?: string
}

export interface WormPushResult {
  pushed_at: string
  bucket: string
  object_key: string
  bytes: number
  lock_mode: string
  retention_days: number
  retain_until: string
  etag?: string
}

export interface BlastTarget {
  binary: string
  count: number
  containers?: string[]
  nodes?: string[]
  sample_args?: string
  critical_system: boolean
}

export interface BlastRadiusReport {
  policy_name: string
  window_hours: number
  evaluated_at: string
  total_matches: number
  unique_binaries: number
  unique_containers: number
  unique_nodes: number
  risk_level: 'low' | 'medium' | 'high' | 'critical'
  verdict: string
  system_binaries_hit?: string[]
  top_binaries: BlastTarget[]
  nodes: string[]
}

async function reqJSON<T>(url: string, init?: RequestInit): Promise<T> {
  const headers = new Headers(init?.headers)
  const method = (init?.method ?? 'GET').toUpperCase()
  if (method !== 'GET' && method !== 'HEAD') {
    const token = heldToken()
    if (token) headers.set(TOKEN_HEADER, token)
    if (!headers.has('Content-Type')) headers.set('Content-Type', 'application/json')
  }
  const resp = await fetch(url, { ...init, headers, credentials: 'same-origin' })
  if (!resp.ok) {
    let msg = `HTTP ${String(resp.status)}`
    try {
      const body = (await resp.json()) as { detail?: string; error?: string; title?: string }
      msg = body.detail ?? body.error ?? body.title ?? msg
    } catch {
      // ignore non-JSON errors
    }
    throw new Error(msg)
  }
  return (await resp.json()) as T
}

export const governanceApi = {
  aiAgents: (node?: string) => reqJSON<AIAgentReport>(node ? `/api/v1/ai-agents?node=${encodeURIComponent(node)}` : '/api/v1/ai-agents'),

  lateralMovement: () => reqJSON<LateralReport>('/api/v1/nodes/lateral-movement'),

  rolloutMonitorPack: (body: { cluster?: string; canary_percent: number; pack_id: string; reason: string }) =>
    reqJSON<RolloutResult>('/api/v1/nodes/policy-rollout', {
      method: 'POST',
      body: JSON.stringify({ ...body, mode: 'monitor' }),
    }),

  listFourEyes: (status?: string) =>
    reqJSON<{ require_four_eyes?: boolean; approvals: FourEyesApproval[] }>(
      status ? `/api/v1/seals/approvals?status=${encodeURIComponent(status)}` : '/api/v1/seals/approvals',
    ),

  createFourEyes: (body: { kind: string; subject: string; node_id?: string; reason: string; actor?: string }) =>
    reqJSON<FourEyesApproval>('/api/v1/seals/approvals', { method: 'POST', body: JSON.stringify(body) }),

  cosignFourEyes: (
    id: string,
    body: { actor: string; reason: string; signature_alg?: string; public_key_hex?: string; signature_hex?: string },
  ) =>
    reqJSON<FourEyesApproval>(`/api/v1/seals/approvals/${encodeURIComponent(id)}/cosign`, {
      method: 'POST',
      body: JSON.stringify(body),
    }),

  rejectFourEyes: (id: string, body: { actor: string; reason: string }) =>
    reqJSON<FourEyesApproval>(`/api/v1/seals/approvals/${encodeURIComponent(id)}/reject`, {
      method: 'POST',
      body: JSON.stringify(body),
    }),

  compliancePosture: (framework?: string) =>
    reqJSON<CompliancePosture>(
      framework && framework !== 'all'
        ? `/api/v1/compliance/posture?framework=${encodeURIComponent(framework)}`
        : '/api/v1/compliance/posture',
    ),

  gitopsExport: (pack: string, cluster: string, namespace: string) =>
    reqJSON<GitOpsBundle>(
      `/api/v1/gitops/export?pack=${encodeURIComponent(pack)}&cluster=${encodeURIComponent(cluster)}&namespace=${encodeURIComponent(namespace)}`,
    ),

  policyBlastRadius: (name: string, hours = 168) =>
    reqJSON<BlastRadiusReport>(`/api/v1/policies/${encodeURIComponent(name)}/blast-radius?hours=${String(hours)}`),

  wormStatus: () => reqJSON<WormStatus>('/api/v1/audit/worm-status'),

  wormPush: () => reqJSON<WormPushResult>('/api/v1/audit/worm-push', { method: 'POST', body: '{}' }),
}
