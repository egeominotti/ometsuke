import { cx, Tag } from '@/components/Primitives'
import { BASE_DENSITY_HEIGHTS, type DemoEvent, type DemoHost } from './dashboardDemoData'

export function FleetOverviewPanel({
  hosts,
  selectedHost,
  spikeCount,
  onSelectHost,
  onOpenApprovals,
  onOpenFeed,
}: {
  hosts: DemoHost[]
  selectedHost: DemoHost
  spikeCount: number
  onSelectHost: (id: string) => void
  onOpenApprovals: () => void
  onOpenFeed: () => void
}) {
  return (
    <div className="space-y-[16px]">
      {/* Event Activity Strip */}
      <div className="border border-border bg-surface p-[14px]">
        <div className="mb-[8px] flex flex-wrap items-center justify-between gap-[8px]">
          <span className="font-mono text-label uppercase text-ink-muted">Live Runtime Activity (Last 60 Minutes)</span>
          <span className="font-mono text-[11px] text-live">
            {spikeCount > 0 ? `${spikeCount + 1} anomalous bursts flagged` : '1 anomalous burst flagged'}
          </span>
        </div>
        <div className="grid h-[56px] grid-cols-12 items-end gap-[6px] border-b border-border pb-[4px]">
          {BASE_DENSITY_HEIGHTS.map((heightCls, idx) => {
            const isSpike = idx === 10 || (spikeCount > 0 && idx === 11)
            const finalHeight = spikeCount > 0 && idx === 11 ? 'h-[96%]' : heightCls
            return (
              <div key={idx} className="flex h-full items-end">
                <div className={cx('w-full', finalHeight, isSpike ? 'bg-danger' : 'bg-live')} />
              </div>
            )
          })}
        </div>
      </div>

      {/* Fleet Grid + Host Inspector */}
      <div className="grid grid-cols-1 gap-[16px] lg:grid-cols-12">
        <div className="grid grid-cols-1 gap-[10px] sm:grid-cols-2 lg:col-span-7">
          {hosts.map((host) => {
            const active = host.id === selectedHost.id
            const tone = host.status === 'alert' ? 'critical' : host.status === 'frozen' ? 'warning' : 'success'
            const label = host.status === 'alert' ? 'Alert' : host.status === 'frozen' ? 'Frozen' : 'Healthy'
            return (
              <button
                key={host.id}
                type="button"
                onClick={() => onSelectHost(host.id)}
                className={cx(
                  'border p-[14px] text-left transition-colors',
                  active
                    ? 'corner-ticks border-live bg-surface-raised'
                    : 'border-border bg-surface hover:border-border-strong',
                )}
              >
                <div className="flex items-center justify-between gap-[8px]">
                  <span className="font-mono text-subtitle text-ink">{host.name}</span>
                  <Tag tone={tone}>{label}</Tag>
                </div>
                <div className="mt-[4px] text-caption font-semibold text-ink">{host.role}</div>
                <div className="mt-[2px] font-mono text-[11px] text-ink-muted">{host.environment}</div>
                <div className="mt-[10px] flex items-center justify-between border-t border-border pt-[8px] font-mono text-[11px] text-ink-muted">
                  <span>{host.activeRules} watch rules</span>
                  <span className="text-live">0 open ports</span>
                </div>
              </button>
            )
          })}
        </div>

        <div className="flex flex-col justify-between border border-border bg-surface p-[16px] lg:col-span-5">
          <div className="space-y-[12px]">
            <div className="flex items-center justify-between gap-[8px] border-b border-border pb-[10px]">
              <div>
                <div className="font-mono text-label uppercase text-live">Host Inspector</div>
                <div className="mt-[2px] font-mono text-title text-ink">{selectedHost.name}</div>
              </div>
              <span className="font-mono text-[11px] text-success">Seen {selectedHost.lastCheck}</span>
            </div>

            <p className="m-0 text-body leading-[21px] text-ink-muted">{selectedHost.summary}</p>

            <dl className="m-0 grid grid-cols-2 gap-[8px] text-caption">
              <div className="border border-border bg-surface-sunken px-[10px] py-[7px]">
                <dt className="font-mono text-[10px] uppercase text-ink-muted">Profile</dt>
                <dd className="m-0 mt-[2px] font-semibold text-ink">{selectedHost.environment}</dd>
              </div>
              <div className="border border-border bg-surface-sunken px-[10px] py-[7px]">
                <dt className="font-mono text-[10px] uppercase text-ink-muted">Connection</dt>
                <dd className="m-0 mt-[2px] font-semibold text-live">Encrypted outbound</dd>
              </div>
              <div className="col-span-2 border border-border bg-surface-sunken px-[10px] py-[7px]">
                <dt className="font-mono text-[10px] uppercase text-ink-muted">Detected AI runtimes</dt>
                <dd className="m-0 mt-[2px] text-ink">
                  {selectedHost.aiTools.length > 0 ? selectedHost.aiTools.join(', ') : 'None running on this host'}
                </dd>
              </div>
            </dl>
          </div>

          <div className="mt-[14px] flex flex-wrap gap-[8px] border-t border-border pt-[12px]">
            <button
              type="button"
              onClick={onOpenFeed}
              className="inline-flex h-[32px] items-center border border-border-strong bg-surface-sunken px-[12px] text-label uppercase tracking-[0.06em] text-ink hover:bg-surface-raised rounded-sm"
            >
              Inspect activity
            </button>
            {selectedHost.status === 'alert' && (
              <button
                type="button"
                onClick={onOpenApprovals}
                className="inline-flex h-[32px] items-center bg-accent px-[12px] text-label uppercase tracking-[0.06em] text-on-accent hover:opacity-90 rounded-sm"
              >
                Review approval
              </button>
            )}
          </div>
        </div>
      </div>
    </div>
  )
}

export function ActivityFeedPanel({
  events,
  selectedEventId,
  filter,
  onFilter,
  onSelectEvent,
  onOpenApprovals,
}: {
  events: DemoEvent[]
  selectedEventId: string
  filter: 'all' | 'ai' | 'alerts'
  onFilter: (f: 'all' | 'ai' | 'alerts') => void
  onSelectEvent: (id: string) => void
  onOpenApprovals: () => void
}) {
  const filtered = events.filter((ev) => {
    if (filter === 'ai') return ev.category === 'ai'
    if (filter === 'alerts') return ev.severity !== 'info'
    return true
  })
  const selected = filtered.find((e) => e.id === selectedEventId) ?? filtered[0] ?? events[0]

  return (
    <div className="grid grid-cols-1 gap-[16px] lg:grid-cols-12">
      <div className="space-y-[10px] lg:col-span-7">
        <div className="flex flex-wrap items-center gap-[6px]">
          {(
            [
              { id: 'all', label: 'All events' },
              { id: 'alerts', label: 'Flagged only' },
              { id: 'ai', label: 'AI agents' },
            ] as const
          ).map((item) => (
            <button
              key={item.id}
              type="button"
              aria-pressed={filter === item.id}
              onClick={() => onFilter(item.id)}
              className={cx(
                'h-[28px] border px-[10px] text-label uppercase tracking-[0.06em] rounded-sm',
                filter === item.id
                  ? 'border-live bg-surface-raised text-ink'
                  : 'border-border bg-surface text-ink-muted hover:text-ink',
              )}
            >
              {item.label}
            </button>
          ))}
        </div>

        <div className="divide-y divide-border border border-border bg-surface">
          {filtered.map((ev) => {
            const active = ev.id === selected.id
            const tone = ev.severity === 'critical' ? 'critical' : ev.severity === 'warning' ? 'warning' : 'info'
            return (
              <button
                key={ev.id}
                type="button"
                onClick={() => onSelectEvent(ev.id)}
                className={cx(
                  'block w-full border-0 px-[12px] py-[10px] text-left transition-colors',
                  active
                    ? 'border-l-2 border-l-live bg-surface-raised'
                    : 'bg-surface hover:bg-surface-sunken',
                )}
              >
                <div className="flex flex-wrap items-center justify-between gap-[6px]">
                  <div className="flex items-center gap-[8px]">
                    <Tag tone={tone}>{ev.status}</Tag>
                    <span className="font-mono text-code-sm font-semibold text-ink">{ev.hostName}</span>
                    <span className="text-caption text-live">{ev.workload}</span>
                  </div>
                  <span className="font-mono text-[11px] tabular text-ink-muted">{ev.time}</span>
                </div>
                <div className="mt-[4px] text-caption text-ink">{ev.summary}</div>
              </button>
            )
          })}
        </div>
      </div>

      <div className="flex flex-col justify-between border border-border bg-surface p-[16px] lg:col-span-5">
        <div className="space-y-[10px]">
          <div className="flex items-center justify-between gap-[8px] border-b border-border pb-[8px]">
            <span className="font-mono text-label uppercase text-live">Incident Detail</span>
            <span className="font-mono text-[11px] text-ink-muted">{selected.time}</span>
          </div>
          <div className="text-subtitle text-ink">{selected.summary}</div>
          <p className="m-0 text-body leading-[21px] text-ink-muted">{selected.detail}</p>
          <div className="border border-border bg-surface-sunken p-[10px] text-caption text-ink">
            <span className="font-mono text-[10px] uppercase text-success">Host availability: </span>
            Workload untouched until an operator explicitly authorizes containment.
          </div>
        </div>

        <div className="mt-[14px] border-t border-border pt-[12px]">
          <button
            type="button"
            onClick={onOpenApprovals}
            className="inline-flex h-[34px] items-center bg-accent px-[14px] text-body-strong text-on-accent hover:opacity-90 rounded-sm"
          >
            Open approval desk
          </button>
        </div>
      </div>
    </div>
  )
}
