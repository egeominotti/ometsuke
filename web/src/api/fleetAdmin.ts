import type { components } from './generated/schema'
import { heldToken } from './http/api'
import { parseResponseError } from './http/problem'

const TOKEN_HEADER = 'Ometsuke-Token'

export interface FleetNodePQ {
  id: string
  hostname: string
  cluster?: string
  labels?: Record<string, string>
  tetragon_version?: string
  kernel_version?: string
  capabilities?: string[]
  loss_count: number
  last_seen: string
  status: 'online' | 'degraded' | 'offline'
  tunnel_live?: boolean
  crypto_suite?: string
  tls_kex?: string
  agent_version?: string
  allow_remote_actions?: boolean
  dfir_risk_score?: number
  hardening_score?: number
}

export interface FleetSummary {
  total: number
  online: number
  degraded: number
  offline: number
  tunnel_live: number
  pq_hybrid: number
  clusters: string[]
}

export interface FleetNodePage {
  nodes: FleetNodePQ[]
  next_cursor?: string
  summary: FleetSummary
}

export interface EnrollmentTokenMeta {
  id: number
  label: string
  cluster?: string
  max_uses: number
  uses_count: number
  expires_at: string
  created_by: string
  created_at: string
  revoked_at?: string
}

export interface TokensListResponse {
  tokens: EnrollmentTokenMeta[]
  hub_public_url: string
  ssh_deploy_allowed: boolean
  crypto_suite?: string
}

export interface CreateTokenRequest {
  label: string
  cluster?: string
  max_uses: number
  ttl_hours: number
  hub_url?: string
  allow_remote_actions?: boolean
  insecure_allow_http?: boolean
}

export interface CreateTokenResponse {
  token: string
  metadata: EnrollmentTokenMeta
  install_url: string
  install_command: string
}

export interface SSHDeployHostState {
  target: string
  status: 'pending' | 'running' | 'enrolled' | 'failed'
  output?: string
  error?: string
  updated: string
}

export interface SSHDeployJob {
  id: string
  created_at: string
  sealed_by: string
  reason: string
  done: boolean
  hosts: SSHDeployHostState[]
}

export interface StartSSHDeployRequest {
  targets: string[]
  jump_host?: string
  private_key?: string
  install_url: string
  extra_args?: string
  reason: string
}

async function getJSON<T>(path: string): Promise<T> {
  const res = await fetch(path, { headers: { Accept: 'application/json' } })
  if (!res.ok) throw await parseResponseError(res, `${path} failed (${String(res.status)})`)
  return (await res.json()) as T
}

async function mutateJSON<T>(method: 'POST' | 'DELETE', path: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json', Accept: 'application/json' }
  const tok = heldToken()
  if (tok !== '') headers[TOKEN_HEADER] = tok
  const res = await fetch(path, { method, headers, body: body !== undefined ? JSON.stringify(body) : '{}' })
  if (!res.ok) throw await parseResponseError(res, `${method} ${path} failed (${String(res.status)})`)
  return (await res.json()) as T
}

export const fleetAdminApi = {
  nodesPage(query: { q?: string; cluster?: string; status?: string; cursor?: string; limit?: number } = {}) {
    const params = new URLSearchParams()
    if (query.q) params.set('q', query.q)
    if (query.cluster) params.set('cluster', query.cluster)
    if (query.status) params.set('status', query.status)
    if (query.cursor) params.set('cursor', query.cursor)
    if (query.limit) params.set('limit', String(query.limit))
    const qs = params.toString()
    return getJSON<FleetNodePage>(qs ? `/api/v1/nodes/page?${qs}` : '/api/v1/nodes/page')
  },
  listTokens: () => getJSON<TokensListResponse>('/api/v1/nodes/tokens'),
  createToken: (body: CreateTokenRequest) => mutateJSON<CreateTokenResponse>('POST', '/api/v1/nodes/tokens', body),
  revokeToken: (id: number) => mutateJSON<{ revoked: boolean; id: number }>('DELETE', `/api/v1/nodes/tokens/${String(id)}`),
  deleteNode: (id: string) => mutateJSON<{ revoked: boolean; node_id: string }>('DELETE', `/api/v1/nodes/${encodeURIComponent(id)}`),
  executeRemoteAction: (nodeId: string, body: components['schemas']['ActionExecuteRequest']) =>
    mutateJSON<components['schemas']['ActionExecuteOutcome']>('POST', `/api/v1/nodes/${encodeURIComponent(nodeId)}/actions`, body),
  startSSHDeploy: (body: StartSSHDeployRequest) => mutateJSON<SSHDeployJob>('POST', '/api/v1/nodes/ssh-deploy', body),
  getSSHDeploy: (jobId: string) => getJSON<SSHDeployJob>(`/api/v1/nodes/ssh-deploy?job_id=${encodeURIComponent(jobId)}`),
}
