import { useVirtualizer } from '@tanstack/react-virtual'
import { useRef } from 'react'
import type { FleetNodePQ } from '@/api/fleetAdmin'
import { Button } from '@/components/Button'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { count, printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'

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
}: {
  rows: FleetNodePQ[]
  selectedId?: string
  activeScopeId: string | null
  onSelect: (id: string) => void
}) {
  const scrollRef = useRef<HTMLDivElement>(null)
  // TanStack Virtual returns functions that cannot be memoised; it is used as its examples do.
  // eslint-disable-next-line react-hooks/incompatible-library
  const virtualizer = useVirtualizer({
    count: rows.length,
    getScrollElement: () => scrollRef.current,
    estimateSize: () => 42,
    overscan: 8,
    initialRect: { width: 840, height: 500 },
  })
  const items = virtualizer.getVirtualItems()

  return (
    <div ref={scrollRef} className="max-h-[540px] overflow-y-auto">
      <div style={{ height: `${String(virtualizer.getTotalSize())}px`, position: 'relative' }}>
        {items.map((item) => {
          const node = rows[item.index]
          if (!node) return null
          const active = selectedId === node.id
          return (
            <div
              key={node.id}
              style={{ position: 'absolute', top: 0, left: 0, width: '100%', transform: `translateY(${String(item.start)}px)` }}
              className={
                active
                  ? 'flex items-center justify-between gap-[12px] border-b border-border bg-(--figure-selected) px-[16px] py-[8px] shadow-[inset_2px_0_0_var(--live)]'
                  : 'flex items-center justify-between gap-[12px] border-b border-border px-[16px] py-[8px]'
              }
            >
              <div className="flex min-w-0 items-center gap-[8px]">
                <button
                  type="button"
                  aria-pressed={active}
                  onClick={() => onSelect(node.id)}
                  className="cursor-pointer border-0 bg-transparent p-0 font-mono text-code-sm text-link underline [font-family:inherit]"
                >
                  {printable(node.id)}
                </button>
                <span className="truncate font-mono text-caption text-ink-muted">
                  {!node.cluster ? 'standalone' : printable(node.cluster)}
                </span>
                {node.crypto_suite && <Tag tone="live">PQ</Tag>}
                {activeScopeId === node.id && <Tag tone="warning" filled>SCOPED</Tag>}
              </div>
              <div className="flex shrink-0 items-center gap-[10px]">
                <Tag tone={STATUS_TONE[node.status]}>{node.status}</Tag>
                <span className="font-mono text-caption text-ink-muted">{daySecond(node.last_seen)}</span>
              </div>
            </div>
          )
        })}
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
  return (
    <Panel as="section" aria-label="Managed nodes" className="min-w-0 flex-[3_1_520px] overflow-x-auto">
      {rows.length > 50 ? (
        <VirtualNodeList rows={rows} selectedId={selectedId} activeScopeId={activeScopeId} onSelect={onSelect} />
      ) : (
        <table className="w-full border-collapse text-left text-body">
          <thead>
            <tr className="border-b border-border text-label text-ink-muted uppercase">
              <th className="px-[16px] py-[10px] font-semibold">Node</th>
              <th className="px-[12px] py-[10px] font-semibold">Cluster</th>
              <th className="px-[12px] py-[10px] font-semibold">Status</th>
              <th className="px-[12px] py-[10px] font-semibold">Tetragon</th>
              <th className="px-[12px] py-[10px] font-semibold">Lost</th>
              <th className="px-[16px] py-[10px] font-semibold">Last seen</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((node) => {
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
