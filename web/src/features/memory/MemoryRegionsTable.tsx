import { cx } from '@/components/cx'
import { Panel } from '@/components/Panel'
import { Rail } from '@/components/Rail'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'
import {
  flagMeta,
  formatMemKB,
  type MemoryEventRef,
  type MemoryRegion,
  regionKindTone,
  severityTone,
} from './memoryModel'

export interface MemoryRegionsTableProps {
  regions: MemoryRegion[]
  mapsReadable: boolean
  selectedStart: string | undefined
  onSelectRegion: (start: string) => void
}

/** Interactive virtual memory areas (VMA) table with W^X permission highlighting. */
export function MemoryRegionsTable({ regions, mapsReadable, selectedStart, onSelectRegion }: MemoryRegionsTableProps) {
  return (
    <Panel as="section" aria-label="Process virtual memory regions table" className="min-w-0">
      <div className="grid grid-cols-[12px_58px_minmax(0,1fr)_88px_76px] items-center gap-x-[10px] bg-surface-sunken px-[12px] py-[8px] text-label text-ink-muted uppercase">
        <div>
          <span className="sr-only">Risk</span>
        </div>
        <div>Perms</div>
        <div>Virtual address &amp; backing path</div>
        <div>Kind</div>
        <div className="text-right">Size</div>
      </div>
      <div className="max-h-[560px] overflow-y-auto">
        {regions.length === 0 ? (
          <p className="m-0 px-[14px] py-[16px] text-caption text-ink-muted">
            {mapsReadable ? 'No virtual memory areas match this filter.' : 'VMA regions require live Linux /proc/<pid>/maps access.'}
          </p>
        ) : (
          regions.map((r) => {
            const selected = selectedStart === r.start
            const st = severityTone(r.severity)
            return (
              <div
                key={`${r.start}-${r.end}`}
                className={cx(
                  'grid grid-cols-[12px_58px_minmax(0,1fr)_88px_76px] items-center gap-x-[10px] border-t border-border px-[12px] py-[8px] transition-colors',
                  selected ? 'bg-surface-raised' : 'hover:bg-surface-sunken',
                )}
              >
                <Rail tone={selected ? 'live' : r.flags.length > 0 ? st.tone : 'success'} strong={selected} />
                <span
                  className={cx(
                    'font-mono text-code-sm font-semibold',
                    r.writable && r.executable ? 'text-danger' : r.executable ? 'text-live' : 'text-ink-muted',
                  )}
                >
                  {printable(r.perms)}
                </span>
                <button
                  type="button"
                  onClick={() => onSelectRegion(r.start)}
                  aria-pressed={selected}
                  className="flex w-full min-w-0 cursor-pointer flex-col items-start gap-[2px] overflow-hidden border-0 bg-transparent p-0 text-left"
                >
                  <div className="flex w-full min-w-0 items-center gap-[6px]">
                    <span className="truncate font-mono text-code-sm font-semibold text-ink">
                      {printable(r.pathname || '[anonymous]')}
                    </span>
                    {r.flags.slice(0, 2).map((fl) => {
                      const fm = flagMeta(fl)
                      return (
                        <Tag key={fl} tone={fm.tone} filled={fm.filled}>
                          {fm.label}
                        </Tag>
                      )
                    })}
                  </div>
                  <span className="w-full truncate font-mono text-code-sm text-ink-muted">
                    {`0x${printable(r.start)} – 0x${printable(r.end)}`}
                  </span>
                </button>
                <div>
                  <Tag tone={regionKindTone(r.kind)}>{printable(r.kind)}</Tag>
                </div>
                <span className="text-right font-mono text-code-sm text-ink-muted">{formatMemKB(r.size_kb)}</span>
              </div>
            )
          })
        )}
      </div>
    </Panel>
  )
}

/** Correlated Tetragon eBPF memory syscall events table for one process. */
export function MemoryEventsTable({ events }: { events: MemoryEventRef[] }) {
  return (
    <Panel as="section" scroll label="Correlated Tetragon eBPF memory hooks">
      <div role="table" aria-label="Correlated Tetragon eBPF memory hooks" className="min-w-[600px]">
        <div
          role="row"
          className="grid grid-cols-[132px_180px_minmax(0,1fr)_90px] bg-surface-sunken px-[14px] py-[8px] text-label text-ink-muted uppercase"
        >
          <div role="columnheader">Timestamp</div>
          <div role="columnheader">eBPF hook</div>
          <div role="columnheader">Policy &amp; arguments</div>
          <div role="columnheader">Severity</div>
        </div>
        {events.length === 0 ? (
          <p className="m-0 px-[14px] py-[16px] text-caption text-ink-muted">
            No memory-related Tetragon hooks (memfd_create, mprotect, ptrace, process_vm_writev, mmap) recorded for this PID.
          </p>
        ) : (
          events.map((ev) => {
            const st = severityTone(ev.severity)
            return (
              <div
                key={ev.id}
                role="row"
                className="grid grid-cols-[132px_180px_minmax(0,1fr)_90px] items-center gap-x-[10px] border-t border-border px-[14px] py-[9px] font-mono text-code-sm"
              >
                <div role="cell" className="text-ink-muted">
                  {daySecond(ev.at)}
                </div>
                <div role="cell" className="truncate font-semibold text-live">
                  {printable(ev.hook)}
                </div>
                <div role="cell" className="flex min-w-0 flex-col">
                  <span className="truncate font-semibold text-ink">{printable(ev.policy || 'memory monitor')}</span>
                  {ev.detail !== '' && <span className="truncate text-caption text-ink-muted">{printable(ev.detail)}</span>}
                </div>
                <div role="cell">
                  <Tag tone={st.tone} filled={st.filled}>
                    {printable(ev.severity)}
                  </Tag>
                </div>
              </div>
            )
          })
        )}
      </div>
    </Panel>
  )
}
