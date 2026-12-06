import { useQuery } from '@tanstack/react-query'
import { useEffect, useState } from 'react'

import { isPermanentError } from '@/api/enterprise'
import { messageOf } from '@/api/hooks/loadable'
import { useActiveNode } from '@/api/nodeScope'
import { useClient } from '@/api/provider'
import { AppLink } from '@/components/AppLink'
import { Button } from '@/components/Button'
import { cx } from '@/components/cx'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { Rail } from '@/components/Rail'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'
import { FirewallFlowInspector } from './FirewallFlowInspector'
import { destClassMeta, formatEndpoint, verdictMeta } from './firewallModel'
import { FirewallListenersTable, FirewallWorkloadsTable } from './FirewallTables'
import { FirewallTopologySVG } from './FirewallTopologySVG'

type ViewTab = 'all' | 'alerts' | 'listeners' | 'workloads'

/**
 * Real-time Firewall Live visual topology observatory.
 * Combines live /proc/net socket state, eBPF cgroup egress workload gates,
 * and Tetragon's live network hook stream.
 */
export function FirewallLivePage() {
  const client = useClient()
  const activeNode = useActiveNode()
  const [paused, setPaused] = useState(false)
  const [tab, setTab] = useState<ViewTab>('all')
  const [query, setQuery] = useState('')
  const [selectedFlowId, setSelectedFlowId] = useState<string | undefined>(undefined)
  const [tickerState, setTickerState] = useState<{ node: string | null; items: string[] }>({ node: activeNode, items: [] })
  const liveTicker = tickerState.node === activeNode ? tickerState.items : []

  const snapQuery = useQuery({
    queryKey: ['firewall', 'live', activeNode ?? 'local'],
    queryFn: () => client.firewallLive.snapshot(),
    retry: (count, err) => !isPermanentError(err) && count < 1,
    refetchInterval: (q) => (paused || isPermanentError(q.state.error) ? false : 2000),
  })

  useEffect(() => {
    if (paused) return
    const sub = client.ledger.stream({
      onEntry(entry) {
        if (activeNode && entry.node !== activeNode) return
        const hook = (entry.hook ?? '').toLowerCase()
        if (hook.includes('tcp') || hook.includes('sock') || hook.includes('connect') || hook.includes('inet')) {
          const label = `${entry.process.binary || 'proc'} (${String(entry.process.pid)}) · ${entry.hook || entry.kind}`
          setTickerState((prev) => ({
            node: activeNode,
            items: [label, ...(prev.node === activeNode ? prev.items : [])].slice(0, 4),
          }))
        }
      },
      onReset() {},
      onStatus() {},
      onOpen() {},
    })
    return () => sub.close()
  }, [activeNode, client, paused])

  const snap = snapQuery.data
  const needle = query.trim().toLowerCase()

  const filteredFlows = (snap?.flows ?? []).filter((f) => {
    if (tab === 'alerts' && f.verdict !== 'flagged' && f.verdict !== 'blocked') return false
    if (needle === '') return true
    return (
      f.workload.toLowerCase().includes(needle) ||
      f.binary.toLowerCase().includes(needle) ||
      f.dest_addr.toLowerCase().includes(needle) ||
      String(f.dest_port).includes(needle) ||
      f.dest_class.toLowerCase().includes(needle) ||
      f.verdict.toLowerCase().includes(needle) ||
      f.policy.toLowerCase().includes(needle) ||
      f.hook.toLowerCase().includes(needle)
    )
  })

  const selectedFlow = (snap?.flows ?? []).find((f) => f.id === selectedFlowId) ?? filteredFlows[0]
  const alertCount = (snap?.flagged_flows ?? 0) + (snap?.blocked_flows ?? 0)

  return (
    <>
      <PageHeader
        seal={<SectionSeal icon="enforce" size={32} />}
        title="Firewall live"
        crumb={{ label: 'Firewall', to: '/protection/egress' }}
      >
        <AppLink href="/protection/egress">Allowlist rules</AppLink>
        <AppLink href="/kernel-live">Kernel live</AppLink>
        <AppLink href="/memory">Memory forensics</AppLink>
        <AppLink href="/policies/load?catalog=1">Network policies</AppLink>
      </PageHeader>

      {snapQuery.isLoading && <StatePanel state="loading">Reading live firewall topology and host sockets</StatePanel>}
      {snapQuery.isError && (
        <StatePanel state="error" onRetry={() => void snapQuery.refetch()}>
          {printable(messageOf(snapQuery.error))}
        </StatePanel>
      )}

      {snap !== undefined && (
        <>
          <Panel className="flex flex-wrap items-center justify-between gap-[12px] px-[18px] py-[14px]">
            <div className="flex min-w-[260px] flex-1 flex-col gap-[4px]">
              <div className="flex flex-wrap items-center gap-[8px]">
                <Tag tone={paused ? 'warning' : 'live'} filled={!paused}>
                  {paused ? 'paused' : 'live · 2s'}
                </Tag>
                <span className="font-mono text-code-sm font-semibold text-ink">
                  {`${printable(snap.hostname || 'host')} · eBPF cgroup & network observatory`}
                </span>
                {snap.blocked_flows > 0 && (
                  <Tag tone="danger" filled>
                    {`${String(snap.blocked_flows)} blocked`}
                  </Tag>
                )}
                {snap.flagged_flows > 0 && <Tag tone="warning">{`${String(snap.flagged_flows)} flagged`}</Tag>}
                {snap.exposed_listeners > 0 && (
                  <Tag tone="warning">{`${String(snap.exposed_listeners)} exposed port(s)`}</Tag>
                )}
                {!snap.live && <Tag tone="warning">ledger synthesis</Tag>}
              </div>
              <p className="m-0 text-caption text-ink-muted">
                {`${String(snap.total_flows)} active flow(s) (${String(snap.allowed_flows)} allowed, ${String(snap.observed_flows)} observed, ${String(snap.flagged_flows)} flagged, ${String(snap.blocked_flows)} blocked), ${String(snap.workloads.length)} workload gate(s), ${String(snap.total_listeners)} listening socket(s) · updated ${daySecond(snap.captured_at)}.`}
              </p>
            </div>
            <div className="flex items-center gap-[8px]">
              <Button variant="outline" size={28} onClick={() => void snapQuery.refetch()}>
                Refresh now
              </Button>
              <Button variant={paused ? 'primary' : 'outline'} size={28} onClick={() => setPaused((v) => !v)}>
                {paused ? 'Resume live' : 'Pause stream'}
              </Button>
            </div>
          </Panel>

          {liveTicker.length > 0 && (
            <Panel className="flex flex-wrap items-center gap-[10px] border-l-2 border-l-live bg-surface-sunken px-[14px] py-[8px] font-mono text-code-sm">
              <span className="text-label text-live uppercase">Live net SSE</span>
              {liveTicker.map((item, idx) => (
                <span key={`${item}-${String(idx)}`} className="border border-border bg-surface px-[6px] py-[2px] text-ink">
                  {printable(item)}
                </span>
              ))}
            </Panel>
          )}

          <FirewallTopologySVG
            snapshot={snap}
            selectedFlowId={selectedFlow?.id}
            onSelectFlow={(flow) => {
              setSelectedFlowId(flow.id)
              setTab('all')
            }}
            onSelectWorkload={(name) => {
              setTab('all')
              setQuery(name)
            }}
            onSelectDestClass={(cls) => {
              setTab('all')
              setQuery(cls)
            }}
          />

          <Panel className="flex flex-wrap items-center justify-between gap-[12px] p-[14px]">
            <div role="group" aria-label="Firewall live view mode" className="flex flex-wrap gap-[6px]">
              {(
                [
                  ['all', `All flows (${String(snap.total_flows)})`],
                  ['alerts', `Flagged & blocked (${String(alertCount)})`],
                  ['listeners', `Listening ports (${String(snap.total_listeners)})`],
                  ['workloads', `Workload gates (${String(snap.workloads.length)})`],
                ] as [ViewTab, string][]
              ).map(([id, label]) => (
                <button
                  key={id}
                  type="button"
                  aria-pressed={tab === id}
                  onClick={() => setTab(id)}
                  className={cx(
                    'inline-flex h-[30px] cursor-pointer items-center rounded-[3px] border px-[10px] text-[13px] transition-colors',
                    tab === id
                      ? 'border-live bg-surface-raised font-semibold text-ink'
                      : 'border-border bg-surface text-ink-muted hover:border-border-strong hover:text-ink',
                  )}
                >
                  {label}
                </button>
              ))}
            </div>

            <div className="flex flex-wrap items-center gap-[8px]">
              {query !== '' && (
                <Button variant="outline" size={28} onClick={() => setQuery('')}>
                  Clear filter
                </Button>
              )}
              <label className="flex items-center">
                <span className="sr-only">Filter firewall flows, workloads, IPs or ports</span>
                <input
                  type="search"
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  placeholder="Filter workload, IP, port, class or policy"
                  aria-label="Filter firewall flows, workloads, IPs or ports"
                  className="h-[32px] w-[260px] rounded-[3px] border border-border-strong bg-surface-sunken px-[10px] text-[13px] text-ink placeholder:text-ink-muted focus:border-focus focus:outline-none"
                />
              </label>
            </div>
          </Panel>

          {tab === 'listeners' ? (
            <FirewallListenersTable listeners={snap.listeners} needle={needle} />
          ) : tab === 'workloads' ? (
            <FirewallWorkloadsTable workloads={snap.workloads} needle={needle} />
          ) : (
            <div className="grid grid-cols-1 items-start gap-[16px] xl:grid-cols-[minmax(0,1fr)_420px]">
              <Panel as="section" aria-label="Live firewall flow ledger" className="min-w-0">
                <div className="grid grid-cols-[12px_minmax(0,1fr)_164px_92px_68px] items-center gap-x-[10px] bg-surface-sunken px-[14px] py-[8px] text-label text-ink-muted uppercase">
                  <div>
                    <span className="sr-only">Verdict</span>
                  </div>
                  <div>Workload &amp; destination</div>
                  <div>Risk class</div>
                  <div>Verdict</div>
                  <div className="text-right">Hits</div>
                </div>
                <div className="max-h-[720px] overflow-y-auto">
                  {filteredFlows.length === 0 ? (
                    <p className="m-0 px-[16px] py-[18px] text-caption text-ink-muted">
                      No matching network flows recorded yet. Load a network monitor policy or inspect the Listening ports tab.
                    </p>
                  ) : (
                    filteredFlows.map((f) => {
                      const selected = selectedFlow?.id === f.id
                      const v = verdictMeta(f.verdict)
                      const cls = destClassMeta(f.dest_class)
                      const endpoint = formatEndpoint(f.dest_addr, f.dest_port)
                      return (
                        <div
                          key={f.id}
                          className={cx(
                            'grid grid-cols-[12px_minmax(0,1fr)_164px_92px_68px] items-center gap-x-[10px] border-t border-border px-[14px] py-[9px] transition-colors',
                            selected ? 'bg-surface-raised' : 'hover:bg-surface-sunken',
                          )}
                        >
                          <Rail tone={selected ? 'live' : v.tone} strong={selected} />
                          <button
                            type="button"
                            onClick={() => setSelectedFlowId(f.id)}
                            aria-pressed={selected}
                            className="flex w-full min-w-0 cursor-pointer flex-col items-start gap-[3px] overflow-hidden border-0 bg-transparent p-0 text-left"
                          >
                            <div className="flex w-full min-w-0 items-center gap-[6px]">
                              <span className="truncate font-mono text-code-sm font-semibold text-ink">{printable(f.workload)}</span>
                              <span className="shrink-0 font-mono text-code-sm text-ink-muted">→</span>
                              <span className="truncate font-mono text-code-sm font-semibold text-live">{printable(endpoint)}</span>
                            </div>
                            <span className="w-full truncate font-mono text-code-sm text-ink-muted">
                              {`${printable(f.binary)} (${String(f.pid)}) · ${printable(f.policy || f.hook)}`}
                            </span>
                          </button>
                          <div>
                            <Tag tone={cls.tone}>{cls.label}</Tag>
                          </div>
                          <div>
                            <Tag tone={v.tone} filled={v.filled}>
                              {v.label}
                            </Tag>
                          </div>
                          <span className="text-right font-mono text-code-sm font-semibold text-ink">{`${String(f.hits)}x`}</span>
                        </div>
                      )
                    })
                  )}
                </div>
              </Panel>

              <FirewallFlowInspector flow={selectedFlow} workloads={snap.workloads} />
            </div>
          )}
        </>
      )}
    </>
  )
}
