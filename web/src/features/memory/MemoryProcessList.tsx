import { useMemo, useState } from 'react'
import { cx } from '@/components/cx'
import { Panel } from '@/components/Panel'
import { Rail } from '@/components/Rail'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { formatMemKB, type ProcessMemorySummary, severityTone } from './memoryModel'

type ProcSort = 'risk' | 'rss' | 'pid'

export interface MemoryProcessListProps {
  processes: ProcessMemorySummary[]
  selectedPid: number | undefined
  onSelectPid: (pid: number) => void
  query: string
  onQueryChange: (q: string) => void
  onlyFlagged: boolean
  onToggleFlagged: () => void
}

/** Left-rail host-wide process memory forensics scanner ranked by anomaly score and RSS. */
export function MemoryProcessList({
  processes,
  selectedPid,
  onSelectPid,
  query,
  onQueryChange,
  onlyFlagged,
  onToggleFlagged,
}: MemoryProcessListProps) {
  const [sortBy, setSortBy] = useState<ProcSort>('risk')
  const needle = query.trim().toLowerCase()
  const visible = useMemo(() => {
    const matched = processes.filter((p) => {
      if (onlyFlagged && p.anomaly_score === 0) return false
      if (needle === '') return true
      return (
        p.name.toLowerCase().includes(needle) ||
        p.binary.toLowerCase().includes(needle) ||
        p.container.toLowerCase().includes(needle) ||
        String(p.pid).includes(needle)
      )
    })
    return [...matched].sort((a, b) => {
      if (sortBy === 'rss') return b.rss_kb - a.rss_kb || a.pid - b.pid
      if (sortBy === 'pid') return a.pid - b.pid
      return b.anomaly_score - a.anomaly_score || b.rss_kb - a.rss_kb
    })
  }, [needle, onlyFlagged, processes, sortBy])

  return (
    <Panel as="section" aria-label="Scanned processes for memory forensics" className="flex min-w-0 flex-col">
      <div className="flex flex-col gap-[8px] border-b border-border bg-surface-sunken p-[12px]">
        <div className="flex items-center justify-between gap-[8px]">
          <span className="text-label text-ink-muted uppercase">{`Processes (${String(visible.length)})`}</span>
          <button
            type="button"
            aria-pressed={onlyFlagged}
            onClick={onToggleFlagged}
            className={cx(
              'cursor-pointer rounded-[3px] border px-[8px] py-[2px] text-[12px] transition-colors',
              onlyFlagged
                ? 'border-danger bg-surface-raised font-semibold text-danger'
                : 'border-border bg-surface text-ink-muted hover:border-border-strong hover:text-ink',
            )}
          >
            {onlyFlagged ? 'Flagged only' : 'Anomalies only'}
          </button>
        </div>
        <div role="group" aria-label="Sort scanned processes" className="flex items-center gap-[4px]">
          <span className="mr-[4px] text-label text-ink-muted uppercase">Sort</span>
          {(['risk', 'rss', 'pid'] as ProcSort[]).map((s) => (
            <button
              key={s}
              type="button"
              aria-pressed={sortBy === s}
              onClick={() => setSortBy(s)}
              className={cx(
                'cursor-pointer rounded-[2px] border px-[7px] py-[1px] font-mono text-code-sm uppercase',
                sortBy === s ? 'border-live bg-surface-raised text-ink' : 'border-border bg-surface text-ink-muted hover:text-ink',
              )}
            >
              {s}
            </button>
          ))}
        </div>
        <label className="flex w-full items-center">
          <span className="sr-only">Filter processes by name, PID or container</span>
          <input
            type="search"
            value={query}
            onChange={(e) => onQueryChange(e.target.value)}
            placeholder="Filter PID, binary or container"
            aria-label="Filter processes by name, PID or container"
            className="h-[30px] w-full rounded-[3px] border border-border-strong bg-surface px-[10px] text-[13px] text-ink placeholder:text-ink-muted focus:border-focus focus:outline-none"
          />
        </label>
      </div>

      <div className="max-h-[820px] overflow-y-auto">
        {visible.length === 0 ? (
          <p className="m-0 p-[14px] text-caption text-ink-muted">No matching processes in current memory scan.</p>
        ) : (
          visible.map((p) => {
            const selected = p.pid === selectedPid
            const st = severityTone(p.top_severity)
            return (
              <div
                key={p.pid}
                className={cx(
                  'grid grid-cols-[12px_minmax(0,1fr)] items-center gap-x-[8px] border-t border-border px-[12px] py-[9px] transition-colors',
                  selected ? 'bg-surface-raised' : 'hover:bg-surface-sunken',
                )}
              >
                <Rail tone={selected ? 'live' : p.anomaly_score > 0 ? st.tone : 'success'} strong={selected} />
                <button
                  type="button"
                  onClick={() => onSelectPid(p.pid)}
                  aria-pressed={selected}
                  className="flex w-full min-w-0 cursor-pointer flex-col items-start gap-[3px] overflow-hidden border-0 bg-transparent p-0 text-left"
                >
                  <div className="flex w-full min-w-0 items-center justify-between gap-[6px]">
                    <span className="truncate font-mono text-code-sm font-semibold text-ink">
                      {`${printable(p.name)} (${String(p.pid)})`}
                    </span>
                    <span className="shrink-0 font-mono text-code-sm text-ink-muted">{formatMemKB(p.rss_kb)}</span>
                  </div>
                  <div className="flex w-full flex-wrap items-center gap-[4px]">
                    {p.anomaly_score > 0 ? (
                      <Tag tone={st.tone} filled={st.filled}>
                        {`risk ${String(p.anomaly_score)}`}
                      </Tag>
                    ) : (
                      <Tag tone="success">clean</Tag>
                    )}
                    {p.memfd_exec_count > 0 && (
                      <Tag tone="danger" filled>
                        {`${String(p.memfd_exec_count)} memfd`}
                      </Tag>
                    )}
                    {p.rwx_count > 0 && <Tag tone="danger">{`${String(p.rwx_count)} RWX`}</Tag>}
                    {p.anon_exec_count > 0 && <Tag tone="warning">{`${String(p.anon_exec_count)} anon-x`}</Tag>}
                    {p.deleted_exec_count > 0 && <Tag tone="warning">{`${String(p.deleted_exec_count)} del`}</Tag>}
                    {p.container !== '' && (
                      <span className="truncate font-mono text-code-sm text-live">{`ctr:${printable(p.container)}`}</span>
                    )}
                  </div>
                </button>
              </div>
            )
          })
        )}
      </div>
    </Panel>
  )
}
