import { getRawJSON, mutateRawJSON } from './http/raw'
import { getActiveNode } from './nodeScope'

export interface AuditChainReport {
  valid: boolean
  total_rows: number
  chained_rows: number
  legacy_rows: number
  head_hash: string
  first_broken_id?: number
  reason: string
}

export interface DFIRSnapshotMeta {
  id: number
  captured_at: string
  hostname: string
  risk_score: number
  kernel_taint: number
  findings_count: number
  chain_sha256: string
}

export interface HardeningSnapshotMeta {
  id: number
  captured_at: string
  hostname: string
  score_percent: number
  hardened: number
  exposed: number
}

export interface SweepDiffReport {
  has_baseline: boolean
  from_captured_at?: string
  to_captured_at: string
  hostname: string
  drift_detected: boolean
  risk_delta: number
  taint_changed: boolean
  prev_taint: number
  curr_taint: number
  modules_count_delta: number
  added_persistence: { category: string; path: string; detail: string }[]
  removed_persistence: { category: string; path: string; detail: string }[]
  added_suid: { path: string; mode: string }[]
  removed_suid: { path: string; mode: string }[]
  added_suspicious_modules: string[]
  new_hidden_pids: number[]
  summary: string
}

export interface WatchlistItem {
  id: number
  kind: 'ip' | 'port' | 'sha256' | 'domain' | 'pattern'
  value: string
  label: string
  severity: string
  mitre: string
  source: string
  created_at: string
}

export interface FIMReport {
  checked_at: string
  hostname: string
  live: boolean
  total_checked: number
  flagged_count: number
  overlay_drifts: number
  package_drifts: number
  items: {
    path: string
    sha256: string
    size_bytes: number
    overlay_upper: boolean
    package_drift: boolean
    suspicious: boolean
    reason?: string
    mitre?: string
  }[]
}

export interface DNSReport {
  observed_domains: number
  flagged_domains: number
  observations: {
    domain: string
    process: string
    hits: number
    entropy: number
    suspicious: boolean
    suspicion_tag?: string
    mitre?: string
  }[]
}

export interface FleetForensicsNode {
  node_id: string
  hostname: string
  updated_at: string
  dfir_risk_score: number
  kernel_taint: number
  dfir_findings: number
  hardening_score: number
  chain_sha256: string
}

export interface FleetIOCHuntResult {
  scanned_at: string
  nodes_scanned: number
  total_matches: number
  results: {
    node_id: string
    hostname: string
    dfir_risk_score: number
    total_matches: number
    matches: { rule_id: string; indicator: string; severity: string; title: string; subject: string }[]
  }[]
}

export const enterpriseApi = {
  verifyAudit: () => getRawJSON<AuditChainReport>('/api/v1/audit/verify'),
  forensicsHistory: () => getRawJSON<{ dfir: DFIRSnapshotMeta[]; hardening: HardeningSnapshotMeta[] }>('/api/v1/forensics/history', { scoped: true }),
  forensicsDiff: (opts?: { from?: number; to?: number }) => {
    const q = new URLSearchParams()
    if (opts?.from) q.set('from', String(opts.from))
    if (opts?.to) q.set('to', String(opts.to))
    const qs = q.toString()
    return getRawJSON<SweepDiffReport>(qs ? `/api/v1/forensics/diff?${qs}` : '/api/v1/forensics/diff', { scoped: true })
  },
  saveSnapshot: () => mutateRawJSON<{ dfir_snapshot: DFIRSnapshotMeta; diff: SweepDiffReport }>('POST', '/api/v1/forensics/snapshot', {}),
  listWatchlist: () => getRawJSON<{ items: WatchlistItem[]; count: number }>('/api/v1/forensics/watchlist'),
  addWatchlist: (item: { kind: string; value: string; label?: string; severity?: string; mitre?: string }) =>
    mutateRawJSON<{ saved: WatchlistItem[]; count: number }>('POST', '/api/v1/forensics/watchlist', item),
  importWatchlist: (format: string, content: string, source = 'console-import') =>
    mutateRawJSON<{ saved: WatchlistItem[]; count: number }>('POST', '/api/v1/forensics/watchlist', { format, content, source }),
  deleteWatchlist: (id: number) => mutateRawJSON<{ deleted: number }>('DELETE', `/api/v1/forensics/watchlist/${String(id)}`),
  fim: () => getRawJSON<FIMReport>('/api/v1/forensics/fim', { scoped: true }),
  dns: () => getRawJSON<DNSReport>('/api/v1/forensics/dns', { scoped: true }),
  fleetForensics: () => getRawJSON<{ nodes: FleetForensicsNode[]; count: number }>('/api/v1/nodes/forensics'),
  fleetIOCHunt: (patterns: string, opts?: { ips?: string; ports?: string; hashes?: string; builtin?: boolean }) => {
    const q = new URLSearchParams()
    if (patterns.trim() !== '') q.set('patterns', patterns.trim())
    if (opts?.ips?.trim()) q.set('ips', opts.ips.trim())
    if (opts?.ports?.trim()) q.set('ports', opts.ports.trim())
    if (opts?.hashes?.trim()) q.set('hashes', opts.hashes.trim())
    if (opts?.builtin === false) q.set('builtin', 'false')
    const qs = q.toString()
    return getRawJSON<FleetIOCHuntResult>(qs ? `/api/v1/nodes/ioc-hunt?${qs}` : '/api/v1/nodes/ioc-hunt')
  },
  bundleUrl: (opts?: { caseId?: number; pid?: number; node?: string | null }) => {
    const q = new URLSearchParams()
    if (opts?.caseId) q.set('case_id', String(opts.caseId))
    if (opts?.pid) q.set('pid', String(opts.pid))
    const activeNode = opts?.node !== undefined ? opts.node : getActiveNode()
    if (activeNode) q.set('node', activeNode)
    const qs = q.toString()
    return qs ? `/api/v1/forensics/bundle?${qs}` : '/api/v1/forensics/bundle'
  },
}
