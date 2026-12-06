import { useQuery } from '@tanstack/react-query'
import { useEffect, useState } from 'react'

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
import { KernelNodeInspector } from './KernelNodeInspector'
import { KernelBridgesTable, KernelModulesTable } from './KernelTables'
import { KernelTopologySVG } from './KernelTopologySVG'
import { buildProcessTree, depthIndentClass, formatRSS, stateLabel } from './kernelTree'

type ViewTab = 'all' | 'kernel' | 'user' | 'bridges' | 'modules'

/**
 * Real-time Kernel Space (Ring 0) and User Space (Ring 3) topology observatory.
 * Combines live /proc lineage snapshots with Tetragon's real-time eBPF hook stream.
 */
export function KernelLivePage() {
  const client = useClient()
  const activeNode = useActiveNode()
  const [paused, setPaused] = useState(false)
  const [tab, setTab] = useState<ViewTab>('all')
  const [query, setQuery] = useState('')
  const [onlyHooked, setOnlyHooked] = useState(false)
  const [selectedPid, setSelectedPid] = useState<number | undefined>(undefined)
  const [tickerState, setTickerState] = useState<{ node: string | null; items: string[] }>({ node: activeNode, items: [] })
  const liveTicker = tickerState.node === activeNode ? tickerState.items : []

  const snapQuery = useQuery({
    queryKey: ['kernel', 'live', activeNode ?? 'local'],
    queryFn: () => client.kernelLive.snapshot(),
    refetchInterval: paused ? false : 2000,
  })

  useEffect(() => {
    if (paused) return
    const sub = client.ledger.stream({
      onEntry(entry) {
        if (activeNode && entry.node && entry.node !== activeNode) return
        const label = `${entry.process.binary || 'proc'} (${String(entry.process.pid)}) · ${entry.hook || entry.kind}`
        setTickerState((prev) => ({
          node: activeNode,
          items: [label, ...(prev.node === activeNode ? prev.items : [])].slice(0, 4),
        }))
      },
      onReset() {},
      onStatus() {},
      onOpen() {},
    })
    return () => sub.close()
  }, [activeNode, client, paused])

  const snap = snapQuery.data
  const allNodes = snap ? [...snap.user_nodes, ...snap.kernel_nodes] : []
  const needle = query.trim().toLowerCase()

  const matchNode = (n: (typeof allNodes)[number]) => {
    if (onlyHooked && n.recent_events === 0) return false
    if (needle === '') return true
    return (
      n.name.toLowerCase().includes(needle) ||
      n.binary.toLowerCase().includes(needle) ||
      n.subsystem.toLowerCase().includes(needle) ||
      n.container.toLowerCase().includes(needle) ||
      String(n.pid).includes(needle) ||
      n.active_hooks.some((h) => h.toLowerCase().includes(needle))
    )
  }

  const baseNodes = snap
    ? tab === 'kernel'
      ? snap.kernel_nodes
      : tab === 'user'
        ? snap.user_nodes
        : allNodes
    : []
  const rows = buildProcessTree(baseNodes.filter(matchNode))
  const selectedNode = allNodes.find((n) => n.pid === selectedPid) ?? rows[0]?.node

  return (
    <>
      <PageHeader seal={<SectionSeal icon="watch" size={32} />} title="Kernel live" crumb={{ label: 'Watch', to: '/' }}>
        <AppLink href="/memory">Memory forensics</AppLink>
        <AppLink href="/protection/egress/live">Firewall live</AppLink>
        <AppLink href="/policies/hardening">Kernel hardening</AppLink>
        <AppLink href="/policies/load?catalog=1">Policy catalog</AppLink>
        <AppLink href="/threats/timeline">Incident timeline</AppLink>
      </PageHeader>

      {snapQuery.isLoading && <StatePanel state="loading">Reading live kernel and user space topology</StatePanel>}
      {snapQuery.isError && (
        <StatePanel state="error" onRetry={() => void snapQuery.refetch()}>
          {snapQuery.error instanceof Error ? snapQuery.error.message : 'Could not read kernel live snapshot.'}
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
                  {`${printable(snap.hostname || 'host')} · Linux ${printable(snap.kernel_release || 'replay')}`}
                </span>
                {!snap.live && <Tag tone="warning">ledger synthesis</Tag>}
              </div>
              <p className="m-0 text-caption text-ink-muted">
                {`${String(snap.kernel_threads)} kernel threads (Ring 0), ${String(snap.user_processes)} user processes (Ring 3, ${String(snap.container_processes)} containerized), ${String(snap.loaded_modules)} loaded modules, ${String(snap.bridges.length)} active eBPF hook bridges · updated ${daySecond(snap.captured_at)}.`}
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
              <span className="text-label text-live uppercase">Live SSE</span>
              {liveTicker.map((item, idx) => (
                <span key={`${item}-${String(idx)}`} className="border border-border bg-surface px-[6px] py-[2px] text-ink">
                  {printable(item)}
                </span>
              ))}
            </Panel>
          )}

          <KernelTopologySVG
            snapshot={snap}
            selectedPid={selectedNode?.pid}
            onSelectPid={(pid) => setSelectedPid(pid)}
            onSelectSubsystem={(sub) => {
              setTab('kernel')
              setQuery(sub)
            }}
          />

          <Panel className="flex flex-wrap items-center justify-between gap-[12px] p-[14px]">
            <div role="group" aria-label="Kernel space view mode" className="flex flex-wrap gap-[6px]">
              {(
                [
                  ['all', `All (${String(snap.total_processes)})`],
                  ['kernel', `Kernel space · Ring 0 (${String(snap.kernel_threads)})`],
                  ['user', `User space · Ring 3 (${String(snap.user_processes)})`],
                  ['bridges', `eBPF bridges (${String(snap.bridges.length)})`],
                  ['modules', `Modules (${String(snap.loaded_modules)})`],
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
              {(tab === 'all' || tab === 'kernel' || tab === 'user') && (
                <Button variant="outline" size={28} aria-pressed={onlyHooked} onClick={() => setOnlyHooked((v) => !v)}>
                  {onlyHooked ? 'Showing hooked PIDs' : 'Hooked only'}
                </Button>
              )}
              {(query !== '' || onlyHooked) && (
                <Button
                  variant="outline"
                  size={28}
                  onClick={() => {
                    setQuery('')
                    setOnlyHooked(false)
                  }}
                >
                  Clear filters
                </Button>
              )}
              <label className="flex items-center">
                <span className="sr-only">Filter kernel and user processes</span>
                <input
                  type="search"
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  placeholder="Filter PID, binary, subsystem or hook"
                  aria-label="Filter kernel and user processes"
                  className="h-[32px] w-[250px] rounded-[3px] border border-border-strong bg-surface-sunken px-[10px] text-[13px] text-ink placeholder:text-ink-muted focus:border-focus focus:outline-none"
                />
              </label>
            </div>
          </Panel>

          {tab === 'modules' ? (
            <KernelModulesTable modules={snap.modules} needle={needle} />
          ) : tab === 'bridges' ? (
            <KernelBridgesTable
              bridges={snap.bridges}
              needle={needle}
              onSelectPid={(pid) => {
                setSelectedPid(pid)
                setTab('all')
              }}
            />
          ) : (
            <div className="grid grid-cols-1 items-start gap-[16px] xl:grid-cols-[minmax(0,1fr)_420px]">
              <Panel as="section" aria-label="Live kernel and user space process tree" className="min-w-0">
                <div className="grid grid-cols-[12px_72px_minmax(0,1fr)_96px_88px] items-center gap-x-[10px] bg-surface-sunken px-[14px] py-[8px] text-label text-ink-muted uppercase">
                  <div>
                    <span className="sr-only">Ring</span>
                  </div>
                  <div>PID</div>
                  <div>Process lineage &amp; hooks</div>
                  <div>Space</div>
                  <div className="text-right">Memory</div>
                </div>
                <div className="max-h-[720px] overflow-y-auto">
                  {rows.length === 0 ? (
                    <p className="m-0 px-[16px] py-[18px] text-caption text-ink-muted">
                      No matching kernel threads or user-space processes in this view.
                    </p>
                  ) : (
                    rows.map(({ node, depth, childCount }) => {
                    const selected = selectedNode?.pid === node.pid
                    const st = stateLabel(node.state)
                    return (
                      <div
                        key={node.pid}
                        className={cx(
                          'grid grid-cols-[12px_72px_minmax(0,1fr)_96px_88px] items-center gap-x-[10px] border-t border-border px-[14px] py-[9px] transition-colors',
                          selected ? 'bg-surface-raised' : 'hover:bg-surface-sunken',
                        )}
                      >
                        <Rail tone={selected ? 'live' : node.recent_events > 0 ? 'warning' : node.space === 'kernel' ? 'warning' : 'success'} strong={selected} />
                        <span className="font-mono text-code-sm text-ink-muted">{String(node.pid)}</span>
                        <button
                          type="button"
                          onClick={() => setSelectedPid(node.pid)}
                          aria-pressed={selected}
                          className={cx('flex min-w-0 cursor-pointer flex-col items-start gap-[3px] border-0 bg-transparent p-0 text-left', depthIndentClass(depth))}
                        >
                          <div className="flex flex-wrap items-center gap-[6px]">
                            <span className="font-mono text-code-sm font-semibold text-ink">
                              {depth > 0 ? '└ ' : ''}
                              {printable(node.name)}
                            </span>
                            <Tag tone={st.tone}>{printable(node.subsystem)}</Tag>
                            {childCount > 0 && (
                              <span className="font-mono text-code-sm text-ink-muted">{`(${String(childCount)})`}</span>
                            )}
                            {node.active_hooks.slice(0, 2).map((h) => (
                              <span key={h} className="border border-warning bg-surface-sunken px-[5px] py-[1px] font-mono text-code-sm text-warning">
                                {printable(h)}
                              </span>
                            ))}
                          </div>
                          {node.container !== '' && (
                            <span className="font-mono text-code-sm text-live">{`container: ${printable(node.container)}`}</span>
                          )}
                        </button>
                        <div>
                          <Tag tone={node.space === 'kernel' ? 'warning' : 'live'}>{node.space === 'kernel' ? 'Ring 0' : 'Ring 3'}</Tag>
                        </div>
                        <span className="text-right font-mono text-code-sm text-ink-muted">{formatRSS(node.rss_kb, node.space)}</span>
                      </div>
                    )
                  })
                  )}
                </div>
              </Panel>

              <KernelNodeInspector node={selectedNode} allNodes={allNodes} bridges={snap.bridges} onSelectPid={(pid) => setSelectedPid(pid)} />
            </div>
          )}
        </>
      )}
    </>
  )
}
