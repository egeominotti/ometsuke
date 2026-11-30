import { useState } from 'react'
import { cx, Tag } from '@/components/Primitives'

interface MemorySegment {
  id: string
  label: string
  range: string
  perms: string
  widthClass: string
  status: 'normal' | 'anomaly' | 'warning'
  backing: string
  finding: string
  recommendation: string
}

const MEMORY_SEGMENTS: MemorySegment[] = [
  {
    id: 'code',
    label: 'Verified Code',
    range: '0x00400000',
    perms: 'r-x',
    widthClass: 'w-[24%]',
    status: 'normal',
    backing: 'Signed application binary on disk',
    finding: 'Read and execute only. Matches expected cryptographic file digest on disk.',
    recommendation: 'Clean baseline segment. No action required.',
  },
  {
    id: 'libs',
    label: 'Shared Libraries',
    range: '0x7f820000',
    perms: 'r-x',
    widthClass: 'w-[22%]',
    status: 'normal',
    backing: 'Standard system libraries',
    finding: 'Expected runtime libraries loaded from immutable system paths.',
    recommendation: 'Clean baseline segment. No action required.',
  },
  {
    id: 'heap',
    label: 'Runtime Heap',
    range: '0x02180000',
    perms: 'rw-',
    widthClass: 'w-[22%]',
    status: 'normal',
    backing: 'Non-executable process data',
    finding: 'Standard writable memory with execute permissions disabled.',
    recommendation: 'Normal runtime allocation.',
  },
  {
    id: 'rwx-anon',
    label: 'In-Memory Payload',
    range: '0x7f9c4000',
    perms: 'rwx',
    widthClass: 'w-[18%]',
    status: 'anomaly',
    backing: 'Anonymous unbacked memory region',
    finding:
      'Writable and executable memory region with no file backing on disk. Common indicator of fileless payload injection inside a child process.',
    recommendation: 'Approve a non-destructive process freeze to capture volatile state safely.',
  },
  {
    id: 'unlinked',
    label: 'Deleted Binary',
    range: '0x55a12000',
    perms: 'r-x',
    widthClass: 'w-[14%]',
    status: 'warning',
    backing: 'Executable removed from disk after launch',
    finding:
      'Running helper executable was deleted from temporary storage immediately after startup to evade file-based scanners.',
    recommendation: 'Capture forensic timeline and review containment in the approval desk.',
  },
]

export function DashboardMemoryForensics({ onOpenApprovals }: { onOpenApprovals: () => void }) {
  const [activeId, setActiveId] = useState('rwx-anon')
  const active = MEMORY_SEGMENTS.find((s) => s.id === activeId) ?? MEMORY_SEGMENTS[3]

  return (
    <div className="grid grid-cols-1 gap-[16px] lg:grid-cols-12">
      <div className="flex flex-col justify-between border border-border bg-surface lg:col-span-8">
        <div>
          <div className="flex flex-wrap items-center justify-between gap-[8px] border-b border-border bg-surface-sunken px-[14px] py-[8px]">
            <div className="flex items-center gap-[8px]">
              <span aria-hidden="true" className="om-live-dot inline-block h-[7px] w-[7px] bg-danger" />
              <span className="font-mono text-label uppercase text-ink">
                MEMORY FORENSICS / READ-ONLY PROCESS ADDRESS MAP
              </span>
            </div>
            <span className="font-mono text-[11px] text-success">NON-INVASIVE INSPECTION</span>
          </div>

          <div className="space-y-[16px] p-[16px]">
            <div className="flex flex-wrap items-center justify-between gap-[10px]">
              <div>
                <div className="font-mono text-code-sm font-semibold text-ink">
                  Target Process: Coding Assistant Child Worker (dev-ai-01)
                </div>
                <div className="text-caption text-ink-muted">
                  Click any memory region below to inspect permissions, backing file integrity, and fileless risk.
                </div>
              </div>
              <Tag tone="critical">2 Memory Anomalies</Tag>
            </div>

            {/* Visual proportional address-space strip (zero inline styles!) */}
            <div className="border border-border bg-surface-sunken p-[12px]">
              <div className="mb-[8px] flex items-center justify-between font-mono text-[10px] uppercase text-ink-muted">
                <span>Process Address Space Map</span>
                <span>5 Mapped Regions</span>
              </div>
              <div className="flex h-[52px] w-full gap-[4px]">
                {MEMORY_SEGMENTS.map((seg) => {
                  const selected = seg.id === activeId
                  const fillCls =
                    seg.status === 'anomaly'
                      ? 'om-scan-flag border-danger bg-danger-soft text-danger'
                      : seg.status === 'warning'
                        ? 'om-scan-flag border-warning bg-warning-soft text-warning'
                        : 'border-live bg-surface text-ink'
                  return (
                    <button
                      key={seg.id}
                      type="button"
                      onClick={() => setActiveId(seg.id)}
                      className={cx(
                        'flex flex-col items-center justify-center border px-[4px] font-mono text-[10px] transition-colors',
                        seg.widthClass,
                        fillCls,
                        selected ? 'border-2 font-semibold' : 'opacity-85 hover:opacity-100',
                      )}
                    >
                      <span className="truncate">{seg.perms}</span>
                      <span className="hidden truncate text-[9px] text-ink-muted sm:inline">{seg.label}</span>
                    </button>
                  )
                })}
              </div>
            </div>

            {/* Tabular segment list */}
            <div className="divide-y divide-border border border-border">
              {MEMORY_SEGMENTS.map((seg) => {
                const selected = seg.id === activeId
                const tone = seg.status === 'anomaly' ? 'critical' : seg.status === 'warning' ? 'warning' : 'success'
                return (
                  <button
                    key={seg.id}
                    type="button"
                    onClick={() => setActiveId(seg.id)}
                    className={cx(
                      'flex w-full flex-wrap items-center justify-between gap-[8px] border-0 px-[12px] py-[8px] text-left transition-colors',
                      selected ? 'border-l-2 border-l-live bg-surface-raised' : 'bg-surface hover:bg-surface-sunken',
                    )}
                  >
                    <div className="flex items-center gap-[10px]">
                      <span className="font-mono text-code-sm text-ink-muted">{seg.range}</span>
                      <span className="font-mono text-code-sm font-semibold text-ink">{seg.perms}</span>
                      <span className="text-caption font-semibold text-ink">{seg.label}</span>
                    </div>
                    <Tag tone={tone}>
                      {seg.status === 'anomaly' ? 'RWX Anomaly' : seg.status === 'warning' ? 'Deleted Binary' : 'Verified'}
                    </Tag>
                  </button>
                )
              })}
            </div>
          </div>
        </div>
      </div>

      <div className="flex flex-col justify-between border border-border bg-surface p-[16px] lg:col-span-4">
        <div className="space-y-[12px]">
          <div className="flex items-center justify-between gap-[8px] border-b border-border pb-[10px]">
            <div>
              <div className="font-mono text-label uppercase text-live">Memory Region Inspector</div>
              <div className="mt-[2px] text-subtitle text-ink">{active.label}</div>
            </div>
            <Tag tone={active.status === 'anomaly' ? 'critical' : active.status === 'warning' ? 'warning' : 'success'}>
              {active.perms}
            </Tag>
          </div>

          <dl className="m-0 space-y-[8px] text-caption">
            <div className="border border-border bg-surface-sunken px-[10px] py-[7px]">
              <dt className="font-mono text-[10px] uppercase text-ink-muted">Backing Source</dt>
              <dd className="m-0 mt-[2px] font-semibold text-ink">{active.backing}</dd>
            </div>
            <div className="border border-border bg-surface-sunken px-[10px] py-[7px]">
              <dt className="font-mono text-[10px] uppercase text-ink-muted">Forensic Finding</dt>
              <dd className="m-0 mt-[2px] leading-[18px] text-ink-muted">{active.finding}</dd>
            </div>
            <div className="border border-border bg-surface-sunken px-[10px] py-[7px]">
              <dt className="font-mono text-[10px] uppercase text-success">Recommended Step</dt>
              <dd className="m-0 mt-[2px] leading-[18px] text-ink">{active.recommendation}</dd>
            </div>
          </dl>
        </div>

        <div className="mt-[14px] space-y-[8px] border-t border-border pt-[12px]">
          <div className="text-caption text-ink-muted">
            Read-only inspection preserves process integrity without modifying live application memory.
          </div>
          <button
            type="button"
            onClick={onOpenApprovals}
            className="inline-flex h-[34px] items-center bg-accent px-[14px] text-body-strong text-on-accent hover:opacity-90 rounded-sm"
          >
            Freeze process in approval desk
          </button>
        </div>
      </div>
    </div>
  )
}
