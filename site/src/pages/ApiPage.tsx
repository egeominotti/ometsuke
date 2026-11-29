import { useEffect, useMemo, useState } from 'react'
import { useSearchParams } from 'react-router'
import { cx, Panel, SectionSeal, Tag, type TagTone } from '@/components/Primitives'
import { ApiTrustBanner, EndpointTryPanel } from '@/components/reference/ApiRequestSandbox'
import { ScenarioSimulator } from '@/components/simulator/ScenarioSimulator'
import { ALL_ENDPOINTS, API_VERSION, REPO_URL } from '@/data/content'
import { OpenIcon } from '@/generated/icons'

const METHOD_TONE: Record<string, TagTone> = {
  GET: 'live',
  POST: 'warning',
  PUT: 'warning',
  PATCH: 'warning',
  DELETE: 'danger',
}

export function ApiPage() {
  const [searchParams] = useSearchParams()
  const [query, setQuery] = useState(searchParams.get('q') ?? '')
  const [group, setGroup] = useState('all')
  const [method, setMethod] = useState('all')
  const [withToken, setWithToken] = useState(true)
  const [remoteNode, setRemoteNode] = useState(false)
  const [showWalkthrough, setShowWalkthrough] = useState(false)

  const groups = useMemo(() => ['all', ...Array.from(new Set(ALL_ENDPOINTS.map((e) => e.group))).sort()], [])

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    return ALL_ENDPOINTS.filter((e) => {
      if (group !== 'all' && e.group !== group) return false
      if (method !== 'all' && e.method !== method) return false
      if (!q) return true
      return `${e.method} ${e.path} ${e.group} ${e.summary} ${e.description} ${e.operationId}`.toLowerCase().includes(q)
    })
  }, [query, group, method])

  const grouped = useMemo(() => {
    const map = new Map<string, typeof filtered>()
    for (const ep of filtered) {
      const list = map.get(ep.group) ?? []
      list.push(ep)
      map.set(ep.group, list)
    }
    return [...map.entries()]
  }, [filtered])

  useEffect(() => {
    document.title = `HTTP API Reference (v${API_VERSION}) — Ometsuke Docs`
  }, [])

  return (
    <div className="mx-auto max-w-[1280px] space-y-[20px] px-[20px] py-[24px] lg:px-[32px]">
      <Panel ticks className="p-[22px]">
        <div className="flex flex-wrap items-start justify-between gap-[14px]">
          <div className="flex items-start gap-[14px]">
            <SectionSeal kind="settings" />
            <div>
              <div className="flex flex-wrap items-center gap-[8px]">
                <span className="text-label uppercase tracking-[0.06em] text-ink-muted">OpenAPI 3.1 Single Source</span>
                <Tag tone="live">v{API_VERSION}</Tag>
                <Tag tone="info">{ALL_ENDPOINTS.length} Endpoints</Tag>
                <Tag tone="warning">Loopback + Mutation Token</Tag>
              </div>
              <h1 className="mt-[4px] mb-[6px] font-display text-[28px] font-medium leading-[34px] text-ink">
                HTTP API Reference
              </h1>
              <p className="m-0 max-w-[74ch] text-body text-ink-muted">
                Generated directly from <code className="font-mono text-code-sm">api/openapi.yaml</code>. Read requests
                bind to loopback only; mutating routes require the run&rsquo;s{' '}
                <code className="font-mono text-code-sm">Ometsuke-Token</code> header (or authenticated operator role).
              </p>
            </div>
          </div>
          <div className="flex flex-wrap items-center gap-[8px]">
            <button
              type="button"
              aria-expanded={showWalkthrough}
              onClick={() => setShowWalkthrough((v) => !v)}
              className="h-[32px] border border-live bg-surface-raised px-[12px] text-label uppercase tracking-[0.06em] text-ink hover:opacity-90 rounded-sm"
            >
              {showWalkthrough ? 'Hide 3D Walkthrough' : '3D PQ RPC Simulator'}
            </button>
            <a
              href={`${REPO_URL}/blob/main/api/openapi.yaml`}
              target="_blank"
              rel="noopener noreferrer"
              className="inline-flex h-[32px] items-center gap-[6px] border border-border-strong px-[12px] text-label uppercase text-ink hover:bg-surface-raised rounded-sm"
            >
              <span>api/openapi.yaml</span>
              <OpenIcon size={12} />
            </a>
          </div>
        </div>
      </Panel>

      {showWalkthrough && <ScenarioSimulator initialScenario="pq-reverse-rpc" />}

      <ApiTrustBanner
        withToken={withToken}
        onToggleToken={() => setWithToken((v) => !v)}
        remoteNode={remoteNode}
        onToggleRemote={() => setRemoteNode((v) => !v)}
      />

      <Panel className="flex flex-wrap items-center gap-[10px] p-[12px]">
        <input
          type="text"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Search path (/api/v1/forensics/ioc-scan), summary, or operationId..."
          className="h-[32px] min-w-[240px] flex-1 border border-border-strong bg-surface-sunken px-[10px] text-body text-ink rounded-sm"
        />
        <select
          aria-label="Filter by API group"
          value={group}
          onChange={(e) => setGroup(e.target.value)}
          className="h-[32px] border border-border-strong bg-surface-sunken px-[10px] text-body text-ink rounded-sm"
        >
          {groups.map((g) => (
            <option key={g} value={g}>
              {g === 'all' ? 'All groups' : g}
            </option>
          ))}
        </select>
        <div className="flex gap-[4px]">
          {['all', 'GET', 'POST', 'PUT', 'DELETE'].map((m) => (
            <button
              key={m}
              type="button"
              onClick={() => setMethod(m)}
              className={cx(
                'h-[32px] border px-[10px] font-mono text-code-sm rounded-sm',
                method === m
                  ? 'border-live bg-surface-raised text-ink'
                  : 'border-border-strong bg-transparent text-ink-muted hover:text-ink',
              )}
            >
              {m === 'all' ? 'All' : m}
            </button>
          ))}
        </div>
      </Panel>

      <div className="space-y-[18px]">
        {grouped.map(([groupName, eps]) => (
          <Panel key={groupName} className="overflow-hidden">
            <div className="flex items-center justify-between border-b border-border bg-surface-sunken px-[16px] py-[10px]">
              <h2 className="m-0 font-display text-[18px] font-medium text-ink">{groupName}</h2>
              <span className="font-mono text-code-sm tabular text-ink-muted">{eps.length} routes</span>
            </div>
            <div className="divide-y divide-border">
              {eps.map((ep) => (
                  <details key={`${ep.method}:${ep.path}`} className="group">
                    <summary className="flex cursor-pointer list-none flex-wrap items-center justify-between gap-[10px] px-[16px] py-[11px] hover:bg-accent-soft">
                      <div className="flex min-w-0 flex-wrap items-center gap-[10px]">
                        <Tag tone={METHOD_TONE[ep.method] ?? 'info'} className="w-[58px] justify-center font-mono">
                          {ep.method}
                        </Tag>
                        <code className="font-mono text-code text-ink">{ep.path}</code>
                        <span className="text-caption text-ink-muted">{ep.summary}</span>
                      </div>
                      <div className="flex items-center gap-[8px]">
                        <Tag tone={ep.mutating ? 'warning' : 'success'}>
                          {ep.mutating ? 'Token / Seal' : 'Read-only'}
                        </Tag>
                      </div>
                    </summary>
                    <div className="space-y-[12px] border-t border-border bg-surface-sunken px-[16px] py-[14px]">
                      {ep.description && <p className="m-0 text-body text-ink-muted">{ep.description}</p>}
                      <EndpointTryPanel ep={ep} withToken={withToken} remoteNode={remoteNode} />
                      {ep.params.length > 0 && (
                        <div className="overflow-x-auto border border-border bg-surface">
                          <table className="w-full border-collapse text-caption">
                            <thead>
                              <tr className="border-b border-border bg-surface-sunken text-left text-label uppercase text-ink-muted">
                                <th className="px-[10px] py-[6px]">Parameter</th>
                                <th className="px-[10px] py-[6px]">In</th>
                                <th className="px-[10px] py-[6px]">Type</th>
                                <th className="px-[10px] py-[6px]">Description</th>
                              </tr>
                            </thead>
                            <tbody className="divide-y divide-border">
                              {ep.params.map((p) => (
                                <tr key={`${p.in}:${p.name}`}>
                                  <td className="px-[10px] py-[6px] font-mono text-ink">
                                    {p.name}
                                    {p.required && <span className="ml-[4px] text-danger">*</span>}
                                  </td>
                                  <td className="px-[10px] py-[6px] font-mono text-ink-muted">{p.in}</td>
                                  <td className="px-[10px] py-[6px] font-mono text-live">{p.type}</td>
                                  <td className="px-[10px] py-[6px] text-ink-muted">{p.description}</td>
                                </tr>
                              ))}
                            </tbody>
                          </table>
                        </div>
                      )}
                      {ep.responses.length > 0 && (
                        <div className="flex flex-wrap gap-[8px]">
                          {ep.responses.map((r) => (
                            <span key={r.status} className="border border-border bg-surface px-[8px] py-[3px] font-mono text-code-sm text-ink-muted">
                              <strong className="text-ink">{r.status}</strong> {r.description}
                            </span>
                          ))}
                        </div>
                      )}
                    </div>
                  </details>
              ))}
            </div>
          </Panel>
        ))}
      </div>
    </div>
  )
}
