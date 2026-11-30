import { useInfiniteQuery, useQuery } from '@tanstack/react-query'
import { useMemo, useState } from 'react'
import { useSearchParams } from 'react-router'
import { type FleetNodePQ, fleetAdminApi } from '@/api/fleetAdmin'
import { governanceApi } from '@/api/governance'
import { usePending } from '@/api/hooks/usePending'
import { useActiveNode } from '@/api/nodeScope'
import { AppLink } from '@/components/AppLink'
import { Button } from '@/components/Button'
import { Select } from '@/components/Field'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { count, printable } from '@/domain/ids'
import { AddNodePanel } from './AddNodePanel'
import { FleetForensicsPanel } from './FleetForensicsPanel'
import { FleetRolloutPanel } from './FleetRolloutPanel'
import { IsometricFleetMap } from './IsometricFleetMap'
import { NodeDetailAside } from './NodeDetailAside'
import { NodePolicyForm } from './NodePolicyForm'
import { NodesTablePanel } from './NodesTablePanel'

function summaryText(nodes: FleetNodePQ[], totalOverride?: { total: number; online: number; degraded: number; offline: number }): string {
  const total = totalOverride?.total ?? nodes.length
  if (total === 0) return 'No remote node agents have reported to this hub yet.'
  const online = totalOverride?.online ?? nodes.filter((n) => n.status === 'online').length
  const degraded = totalOverride?.degraded ?? nodes.filter((n) => n.status === 'degraded').length
  const offline = totalOverride?.offline ?? nodes.filter((n) => n.status === 'offline').length
  return `${count(total)} managed ${total === 1 ? 'node' : 'nodes'}: ${count(online)} online, ${count(degraded)} degraded, ${count(offline)} offline.`
}

export function NodesPage() {
  const [params, setParams] = useSearchParams()
  const activeScopeId = useActiveNode()
  const [queryText, setQueryText] = useState('')
  const [clusterFilter, setClusterFilter] = useState('')
  const [statusFilter, setStatusFilter] = useState('')
  const [view, setView] = useState<'table' | 'isometric'>('table')
  const [showAdd, setShowAdd] = useState(false)

  const nodes = usePending(['fleet', 'nodes'], (c) => c.fleet.listNodes(), true, 10_000)
  const pqPage = useInfiniteQuery({
    queryKey: ['fleet', 'page', queryText, clusterFilter, statusFilter],
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) =>
      fleetAdminApi.nodesPage({
        q: queryText || undefined,
        cluster: clusterFilter || undefined,
        status: statusFilter || undefined,
        cursor: pageParam,
        limit: 100,
      }),
    getNextPageParam: (lastPage) => (lastPage.next_cursor ? lastPage.next_cursor : undefined),
    retry: false,
    refetchInterval: 10_000,
  })

  const pqNodes = useMemo<FleetNodePQ[]>(() => {
    const pages = pqPage.data?.pages ?? []
    const seen = new Set<string>()
    const out: FleetNodePQ[] = []
    for (const page of pages) {
      for (const n of page.nodes) {
        if (!seen.has(n.id)) {
          seen.add(n.id)
          out.push(n)
        }
      }
    }
    return out
  }, [pqPage.data])
  const pqSummary = pqPage.data?.pages[0]?.summary

  const lateral = useQuery({
    queryKey: ['fleet', 'lateral-movement'],
    queryFn: () => governanceApi.lateralMovement(),
    retry: false,
    refetchInterval: 15_000,
  })

  const mergedNodes = useMemo<FleetNodePQ[]>(() => {
    const pqById = new Map(pqNodes.map((n) => [n.id, n]))
    if (nodes.status !== 'ready') return pqNodes
    const base: FleetNodePQ[] = nodes.data.map((n) => ({ ...n, ...(pqById.get(n.id) ?? {}) }))
    if (pqNodes.length > base.length) return pqNodes
    return base
  }, [nodes, pqNodes])

  const clusters = useMemo(() => {
    const set = new Set<string>(pqSummary?.clusters ?? [])
    for (const n of mergedNodes) {
      if (n.cluster && n.cluster.trim() !== '') set.add(n.cluster)
    }
    return Array.from(set).sort((a, b) => a.localeCompare(b))
  }, [mergedNodes, pqSummary])

  const filtered = useMemo(() => {
    const q = queryText.trim().toLowerCase()
    return mergedNodes.filter((n) => {
      if (clusterFilter !== '' && (n.cluster || 'standalone') !== clusterFilter) return false
      if (statusFilter !== '' && n.status !== statusFilter) return false
      if (q === '') return true
      return n.id.toLowerCase().includes(q) || n.hostname.toLowerCase().includes(q) || (n.cluster ?? '').toLowerCase().includes(q)
    })
  }, [mergedNodes, queryText, clusterFilter, statusFilter])

  const selectedId = params.get('node') ?? undefined
  const selected = filtered.find((n) => n.id === selectedId) ?? mergedNodes.find((n) => n.id === selectedId) ?? filtered[0]

  const selectNode = (id: string) => setParams({ node: id }, { replace: true })

  return (
    <>
      <PageHeader seal={<SectionSeal icon="settings" size={32} />} title="Nodes">
        <AppLink href="/governance">AI Guard &amp; Governance</AppLink>
        <AppLink href="/policies">Local policies</AppLink>
        <Button variant="primary" size={28} onClick={() => setShowAdd((open) => !open)}>
          Add node
        </Button>
      </PageHeader>

      {showAdd && <AddNodePanel onClose={() => setShowAdd(false)} />}

      {nodes.status === 'loading' && !pqPage.data && <StatePanel state="loading">Reading fleet nodes</StatePanel>}
      {nodes.status === 'unavailable' && !pqPage.data && <StatePanel state="empty">{nodes.why.text}</StatePanel>}
      {nodes.status === 'error' && !pqPage.data && (
        <StatePanel state="error" onRetry={() => nodes.retry()}>
          {nodes.message}
        </StatePanel>
      )}
      {(nodes.status === 'ready' || pqPage.data !== undefined) && (
        <>
          <div className="flex flex-wrap items-center justify-between gap-[12px]">
            <p className="m-0 max-w-[78ch] text-[15px] leading-[22px]">{summaryText(mergedNodes, pqSummary)}</p>
            <div className="flex flex-wrap items-center gap-[8px]">
              <input
                type="search"
                value={queryText}
                onChange={(e) => setQueryText(e.currentTarget.value)}
                placeholder="Filter by node, host or cluster…"
                aria-label="Filter fleet nodes"
                className="h-[28px] w-[220px] rounded-[2px] border border-border-strong bg-surface-sunken px-[10px] font-mono text-code-sm text-ink"
              />
              <Select
                aria-label="Filter by cluster"
                value={clusterFilter}
                onChange={(e) => setClusterFilter(e.currentTarget.value)}
                className="h-[28px] w-auto min-w-[130px]"
              >
                <option value="">All clusters</option>
                {clusters.map((c) => (
                  <option key={c} value={c}>
                    {printable(c)}
                  </option>
                ))}
              </Select>
              <Select
                aria-label="Filter by status"
                value={statusFilter}
                onChange={(e) => setStatusFilter(e.currentTarget.value)}
                className="h-[28px] w-auto min-w-[116px]"
              >
                <option value="">All statuses</option>
                <option value="online">Online</option>
                <option value="degraded">Degraded</option>
                <option value="offline">Offline</option>
              </Select>
              <Button
                variant={view === 'table' ? 'primary' : 'outline'}
                size={28}
                aria-pressed={view === 'table'}
                onClick={() => setView('table')}
              >
                Table
              </Button>
              <Button
                variant={view === 'isometric' ? 'primary' : 'outline'}
                size={28}
                aria-pressed={view === 'isometric'}
                onClick={() => setView('isometric')}
              >
                Isometric map
              </Button>
            </div>
          </div>

          {mergedNodes.length === 0 ? (
            <Panel className="flex flex-col items-start gap-[10px] p-[20px]">
              <p className="m-0">Enroll your first Linux server using Post-Quantum Zero-Trust 1-click install or ephemeral SSH push.</p>
              <Button variant="primary" onClick={() => setShowAdd(true)}>
                Open Post-Quantum onboarding
              </Button>
            </Panel>
          ) : (
            <div className="flex flex-wrap items-start gap-[16px]">
              {view === 'isometric' ? (
                <IsometricFleetMap
                  nodes={filtered}
                  lateralEdges={lateral.data?.edges ?? []}
                  selectedId={selected?.id}
                  activeScopeId={activeScopeId}
                  onSelect={selectNode}
                />
              ) : (
                <NodesTablePanel
                  rows={filtered}
                  selectedId={selected?.id}
                  activeScopeId={activeScopeId}
                  totalCount={pqSummary?.total}
                  hasMore={Boolean(pqPage.hasNextPage)}
                  onSelect={selectNode}
                  onLoadMore={() => void pqPage.fetchNextPage()}
                />
              )}
              {selected !== undefined && <NodeDetailAside key={selected.id} node={selected} />}
            </div>
          )}
          <FleetRolloutPanel clusters={clusters} />
          <NodePolicyForm key={selected?.id ?? 'all'} selectedNodeId={selected?.id} />
          <FleetForensicsPanel />
        </>
      )}
    </>
  )
}
