import { useVirtualizer } from '@tanstack/react-virtual'
import { type ReactNode, useMemo, useRef, useState } from 'react'
import type { FleetNodePQ } from '@/api/fleetAdmin'
import { Button } from '@/components/Button'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { count, printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'

type SortKey = 'id' | 'status' | 'risk' | 'loss' | 'last_seen'
const STATUS_ORDER: Record<FleetNodePQ['status'], number> = { offline: 0, degraded: 1, online: 2 }

const STATUS_TONE = {
  online: 'success',
  degraded: 'warning',
  offline: 'danger',
} as const

export interface NodesTablePanelProps {
  rows: FleetNodePQ[]
  selectedId?: string
  activeScopeId: string | null
  totalCount?: number
  hasMore: boolean
  onSelect: (id: string) => void
  onLoadMore: () => void
}

function VirtualNodeList({
  rows,
  selectedId,
  activeScopeId,
  onSelect,
  header,
}: {
  rows: FleetNodePQ[]
  selectedId?: string
  activeScopeId: string | null
  onSelect: (id: string) => void
  header: ReactNode
}) {
  const scrollRef = useRef<HTMLDivElement>(null)
  // TanStack Virtual returns functions that cannot be memoised; it is used as its examples do.
  // eslint-disable-next-line react-hooks/incompatible-library
  const virtualizer = useVirtualizer({
    count: rows.length,
    getScrollElement: () => scrollRef.current,
    estimateSize: () => 44,
    overscan: 8,
    initialRect: { width: 840, height: 500 },
  })
  const items = virtualizer.getVirtualItems()

  return (
    <div role="table" aria-label="Managed nodes" className="min-w-[680px]">
      {header}
      <div ref={scrollRef} className="max-h-[540px] overflow-y-auto">
        <div style={{ height: `${String(virtualizer.getTotalSize())}px`, position: 'relative' }}>
          {items.map((item) => {
            const node = rows[item.index]
            if (!node) return null
            const active = selectedId === node.id
            return (
              <div
                key={node.id}
                role="row"
                style={{ position: 'absolute', top: 0, left: 0, width: '100%', transform: `translateY(${String(item.start)}px)` }}
                className={
                  active
                    ? 'grid grid-cols-[minmax(190px,1.5fr)_110px_96px_130px_130px] items-center gap-x-[10px] border-b border-border bg-(--figure-selected) px-[16px] py-[8px] shadow-[inset_2px_0_0_var(--live)]'
                    : 'grid grid-cols-[minmax(190px,1.5fr)_110px_96px_130px_130px] items-center gap-x-[10px] border-b border-border px-[16px] py-[8px]'
                }
              >
                <div role="cell" className="flex min-w-0 items-center gap-[6px]">
                  <button
                    type="button"
                    aria-pressed={active}
                    onClick={() => onSelect(node.id)}
                    className="truncate cursor-pointer border-0 bg-transparent p-0 font-mono text-code-sm text-link underline [font-family:inherit]"
                  >
                    {printable(node.id)}
                  </button>
                  {node.crypto_suite && <Tag tone="live">PQ</Tag>}
                  {node.tunnel_live && (
                    <Tag tone="live" filled>
                      LIVE
                    </Tag>
                  )}
                  {activeScopeId === node.id && (
                    <Tag tone="warning" filled>
                      SCOPED
                    </Tag>
                  )}
                </div>
                <div role="cell" className="truncate font-mono text-caption text-ink-muted">
                  {!node.cluster ? 'standalone' : printable(node.cluster)}
                </div>
                <div role="cell">
                  <Tag tone={STATUS_TONE[node.status]}>{node.status}</Tag>
                </div>
                <div role="cell" className="flex items-center gap-[6px] font-mono text-code-sm">
                  {node.dfir_risk_score !== undefined ? (
                    <Tag tone={node.dfir_risk_score > 0 ? 'danger' : 'success'}>{`${String(node.dfir_risk_score)}/100`}</Tag>
                  ) : (
                    <span className="text-ink-muted">—</span>
                  )}
                  {node.hardening_score !== undefined && node.hardening_score > 0 && (
                    <span className="text-caption text-ink-muted">{`${String(node.hardening_score)}%`}</span>
                  )}
                </div>
                <div role="cell" className="font-mono text-caption text-ink-muted">
                  {daySecond(node.last_seen)}
                </div>
              </div>
            )
          })}
        </div>
      </div>
    </div>
  )
}

export function NodesTablePanel({
  rows,
  selectedId,
  activeScopeId,
  totalCount,
  hasMore,
  onSelect,
  onLoadMore,
}: NodesTablePanelProps) {
  const [sortBy, setSortBy] = useState<SortKey>('id')
  const [sortAsc, setSortAsc] = useState(true)

  const toggleSort = (key: SortKey) => {
    if (sortBy === key) setSortAsc((a) => !a)
    else {
      setSortBy(key)
      setSortAsc(key === 'id')
    }
  }

  const sortedRows = useMemo(() => {
    const dir = sortAsc ? 1 : -1
    return [...rows].sort((a, b) => {
      if (sortBy === 'status') return (STATUS_ORDER[a.status] - STATUS_ORDER[b.status]) * dir
      if (sortBy === 'risk') return ((a.dfir_risk_score ?? 0) - (b.dfir_risk_score ?? 0)) * dir
      if (sortBy === 'loss') return (a.loss_count - b.loss_count) * dir
      if (sortBy === 'last_seen') return a.last_seen.localeCompare(b.last_seen) * dir
      return a.id.localeCompare(b.id) * dir
    })
  }, [rows, sortBy, sortAsc])

  const sortBtn = (key: SortKey, label: string) => (
    <button
      type="button"
      onClick={() => toggleSort(key)}
      className="cursor-pointer border-0 bg-transparent p-0 font-semibold text-label text-ink-muted uppercase hover:text-ink [font-family:inherit]"
    >
      {`${label}${sortBy === key ? (sortAsc ? ' ↑' : ' ↓') : ''}`}
    </button>
  )

  return (
    <Panel as="section" aria-label="Managed nodes" className="min-w-0 flex-[3_1_520px] overflow-x-auto">
      {sortedRows.length > 50 ? (
        <VirtualNodeList
          rows={sortedRows}
          selectedId={selectedId}
          activeScopeId={activeScopeId}
          onSelect={onSelect}
          header={
            <div
              role="row"
              className="grid grid-cols-[minmax(190px,1.5fr)_110px_96px_130px_130px] items-center gap-x-[10px] border-b border-border bg-surface-sunken px-[16px] py-[10px] text-label text-ink-muted uppercase"
            >
              <div role="columnheader">{sortBtn('id', 'Node')}</div>
              <div role="columnheader" className="font-semibold">
                Cluster
              </div>
              <div role="columnheader">{sortBtn('status', 'Status')}</div>
              <div role="columnheader">{sortBtn('risk', 'Risk / Hardening')}</div>
              <div role="columnheader">{sortBtn('last_seen', 'Last seen')}</div>
            </div>
          }
        />
      ) : (
        <table className="w-full border-collapse text-left text-body">
          <thead>
            <tr className="border-b border-border text-label text-ink-muted uppercase">
              <th className="px-[16px] py-[10px] font-semibold">{sortBtn('id', 'Node')}</th>
              <th className="px-[12px] py-[10px] font-semibold">Cluster</th>
              <th className="px-[12px] py-[10px] font-semibold">{sortBtn('status', 'Status')}</th>
              <th className="px-[12px] py-[10px] font-semibold">{sortBtn('risk', 'Risk / Hardening')}</th>
              <th className="px-[12px] py-[10px] font-semibold">Tetragon</th>
              <th className="px-[12px] py-[10px] font-semibold">{sortBtn('loss', 'Lost')}</th>
              <th className="px-[16px] py-[10px] font-semibold">{sortBtn('last_seen', 'Last seen')}</th>
            </tr>
          </thead>
          <tbody>
            {sortedRows.map((node) => {
              const active = selectedId === node.id
              return (
                <tr
                  key={node.id}
                  className={
                    active
                      ? 'border-b border-border bg-(--figure-selected) shadow-[inset_2px_0_0_var(--live)]'
                      : 'border-b border-border last:border-b-0'
                  }
                >
                  <td className="px-[16px] py-[10px] font-mono text-code-sm">
                    <div className="flex flex-wrap items-center gap-[6px]">
                      <button
                        type="button"
                        aria-pressed={active}
                        onClick={() => onSelect(node.id)}
                        className="cursor-pointer border-0 bg-transparent p-0 font-mono text-code-sm text-link underline [font-family:inherit]"
                      >
                        {printable(node.id)}
                      </button>
                      {node.crypto_suite && <Tag tone="live">PQ</Tag>}
                      {node.tunnel_live && <Tag tone="live" filled>LIVE</Tag>}
                      {activeScopeId === node.id && <Tag tone="warning" filled>SCOPED</Tag>}
                    </div>
                  </td>
                  <td className="px-[12px] py-[10px] font-mono text-code-sm text-ink-muted">
                    {!node.cluster ? 'standalone' : printable(node.cluster)}
                  </td>
                  <td className="px-[12px] py-[10px]">
                    <Tag tone={STATUS_TONE[node.status]}>{node.status}</Tag>
                  </td>
                  <td className="px-[12px] py-[10px] font-mono text-code-sm">
                    <div className="flex flex-wrap items-center gap-[6px]">
                      {node.dfir_risk_score !== undefined ? (
                        <Tag tone={node.dfir_risk_score > 0 ? 'danger' : 'success'}>{`${String(node.dfir_risk_score)}/100`}</Tag>
                      ) : (
                        <span className="text-ink-muted">—</span>
                      )}
                      {node.hardening_score !== undefined && node.hardening_score > 0 && (
                        <span className="text-caption text-ink-muted">{`${String(node.hardening_score)}%`}</span>
                      )}
                    </div>
                  </td>
                  <td className="px-[12px] py-[10px] font-mono text-code-sm">{printable(node.tetragon_version || 'unknown')}</td>
                  <td className="px-[12px] py-[10px] font-mono text-code-sm">{count(node.loss_count)}</td>
                  <td className="px-[16px] py-[10px] font-mono text-code-sm text-ink-muted">{daySecond(node.last_seen)}</td>
                </tr>
              )
            })}
          </tbody>
        </table>
      )}
      {hasMore && (
        <div className="flex items-center justify-between border-t border-border px-[16px] py-[8px]">
          <span className="text-caption text-ink-muted">
            {`Showing ${count(rows.length)} of ${count(totalCount ?? rows.length)} managed nodes`}
          </span>
          <Button variant="outline" size={28} onClick={onLoadMore}>
            Load more nodes
          </Button>
        </div>
      )}
    </Panel>
  )
}
