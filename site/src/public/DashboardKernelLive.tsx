import { useState } from 'react'
import { cx, Tag } from '@/components/Primitives'

interface KernelTrack {
  id: string
  workload: string
  host: string
  y: number
  status: 'alert' | 'healthy'
  boundary: string
  kernelSignal: string
  summary: string
  lineage: string
  actionHint: string
}

const KERNEL_TRACKS: KernelTrack[] = [
  {
    id: 'ai-shell',
    workload: 'Coding Assistant',
    host: 'dev-ai-01',
    y: 64,
    status: 'alert',
    boundary: 'Process Launch Gate',
    kernelSignal: 'Flagged shell spawn',
    summary:
      'An AI coding assistant spawned an unexpected child shell attempting an external connection. Captured directly at the operating system boundary before user space could hide it.',
    lineage: 'Coding Assistant → Interactive Shell → External Network Client',
    actionHint: 'Ready for non-destructive process freeze after human sign-off.',
  },
  {
    id: 'api-worker',
    workload: 'Web App & API',
    host: 'app-prod-01',
    y: 146,
    status: 'healthy',
    boundary: 'File & Binary Watch',
    kernelSignal: 'Verified baseline',
    summary:
      'Production web workers are executing verified application binaries with expected file access patterns and zero privilege escalation attempts.',
    lineage: 'Service Manager → Web API Worker → Local Socket',
    actionHint: 'No intervention needed. Continuous passive observation active.',
  },
  {
    id: 'model-runner',
    workload: 'Model Inference',
    host: 'k8s-eu-01',
    y: 228,
    status: 'healthy',
    boundary: 'Credential Boundary',
    kernelSignal: 'Normal read scope',
    summary:
      'Model serving container accesses only mounted model directories and approved local endpoints with zero host credential reads.',
    lineage: 'Container Runtime → Model Server → Mounted Model Volume',
    actionHint: 'Healthy baseline confirmed across active worker replicas.',
  },
]

export function DashboardKernelLive({ onOpenApprovals }: { onOpenApprovals: () => void }) {
  const [activeId, setActiveId] = useState(KERNEL_TRACKS[0].id)
  const active = KERNEL_TRACKS.find((t) => t.id === activeId) ?? KERNEL_TRACKS[0]

  return (
    <div className="grid grid-cols-1 gap-[16px] lg:grid-cols-12">
      <div className="border border-border bg-surface lg:col-span-8">
        <div className="flex flex-wrap items-center justify-between gap-[8px] border-b border-border bg-surface-sunken px-[14px] py-[8px]">
          <div className="flex items-center gap-[8px]">
            <span aria-hidden="true" className="om-live-dot inline-block h-[7px] w-[7px] bg-success" />
            <span className="font-mono text-label uppercase text-ink">
              KERNEL LIVE / USER SPACE TO OPERATING SYSTEM TOPOLOGY
            </span>
          </div>
          <span className="font-mono text-[11px] text-live">CLICK ANY PATH TO INSPECT</span>
        </div>

        <div className="dot-grid p-[14px]">
          <svg
            viewBox="0 0 760 286"
            role="img"
            aria-label="Animated Kernel Live flow showing workloads in User Space crossing the Operating System Boundary into Kernel Supervision"
            className="h-auto w-full"
          >
            {/* Three architectural zone headers */}
            <rect x="12" y="10" width="210" height="266" className="fill-surface/80 stroke-border" strokeWidth="1" />
            <text x="24" y="28" className="fill-ink-muted font-mono text-[10px] font-semibold">ZONE 01 / USER SPACE</text>

            <rect x="275" y="10" width="210" height="266" className="fill-surface-sunken/90 stroke-border-strong" strokeWidth="1.2" strokeDasharray="4 3" />
            <text x="287" y="28" className="fill-live font-mono text-[10px] font-semibold">ZONE 02 / OS BOUNDARY</text>

            <rect x="538" y="10" width="210" height="266" className="fill-surface/80 stroke-border" strokeWidth="1" />
            <text x="550" y="28" className="fill-success font-mono text-[10px] font-semibold">ZONE 03 / KERNEL WATCH</text>

            {KERNEL_TRACKS.map((track) => {
              const selected = track.id === activeId
              const isAlert = track.status === 'alert'
              const strokeCls = isAlert ? 'stroke-danger' : 'stroke-live'
              const flowCls = isAlert ? 'om-flow-alert stroke-danger' : 'om-flow-live stroke-live'
              return (
                <g
                  key={track.id}
                  className="om-iso-layer"
                  data-active={selected}
                  data-dimmed={!selected}
                  onClick={() => setActiveId(track.id)}
                >
                  {/* Animated flow lines */}
                  <line x1="210" y1={track.y + 18} x2="287" y2={track.y + 18} className={flowCls} strokeWidth={selected ? 2.4 : 1.6} />
                  <line x1="473" y1={track.y + 18} x2="550" y2={track.y + 18} className={flowCls} strokeWidth={selected ? 2.4 : 1.6} />

                  {/* Zone 1: User-space workload box */}
                  <rect
                    x="24"
                    y={track.y - 6}
                    width="186"
                    height="48"
                    className={cx('fill-surface-raised', selected ? strokeCls : 'stroke-border-strong')}
                    strokeWidth={selected ? 1.8 : 1.1}
                  />
                  <text x="34" y={track.y + 14} className="fill-ink font-mono text-[11px] font-semibold">{track.workload}</text>
                  <text x="34" y={track.y + 30} className="fill-ink-muted font-mono text-[9.5px]">{track.host}</text>

                  {/* Zone 2: Boundary gate box */}
                  <rect
                    x="287"
                    y={track.y - 6}
                    width="186"
                    height="48"
                    className={cx(isAlert ? 'fill-danger-soft stroke-danger' : 'fill-surface stroke-live')}
                    strokeWidth={selected ? 1.8 : 1.1}
                  />
                  <text x="297" y={track.y + 14} className={cx('font-mono text-[10.5px] font-semibold', isAlert ? 'fill-danger' : 'fill-live')}>
                    {track.boundary}
                  </text>
                  <text x="297" y={track.y + 30} className="fill-ink-muted font-mono text-[9.5px]">
                    {isAlert ? 'Monitor flag raised' : 'Passive observation'}
                  </text>

                  {/* Zone 3: Kernel supervision box */}
                  <rect
                    x="550"
                    y={track.y - 6}
                    width="186"
                    height="48"
                    className={cx(isAlert ? 'fill-warning-soft stroke-warning' : 'fill-success-soft stroke-success')}
                    strokeWidth={selected ? 1.8 : 1.1}
                  />
                  <text x="560" y={track.y + 14} className={cx('font-mono text-[10.5px] font-semibold', isAlert ? 'fill-warning' : 'fill-success')}>
                    {track.kernelSignal}
                  </text>
                  <text x="560" y={track.y + 30} className="fill-ink-muted font-mono text-[9.5px]">
                    {isAlert ? 'Human approval gated' : 'Audit trail synced'}
                  </text>
                </g>
              )
            })}
          </svg>
        </div>

        <div className="grid grid-cols-3 border-t border-border bg-surface-sunken">
          {KERNEL_TRACKS.map((track) => (
            <button
              key={track.id}
              type="button"
              onClick={() => setActiveId(track.id)}
              className={cx(
                'border-0 border-r border-border px-[12px] py-[8px] text-left font-mono text-[11px] last:border-r-0',
                track.id === activeId
                  ? 'border-b-2 border-b-live bg-surface-raised font-semibold text-ink'
                  : 'bg-surface text-ink-muted hover:text-ink',
              )}
            >
              {track.workload}
            </button>
          ))}
        </div>
      </div>

      <div className="flex flex-col justify-between border border-border bg-surface p-[16px] lg:col-span-4">
        <div className="space-y-[12px]">
          <div className="flex items-center justify-between gap-[8px] border-b border-border pb-[10px]">
            <div>
              <div className="font-mono text-label uppercase text-live">Kernel Live Inspector</div>
              <div className="mt-[2px] text-subtitle text-ink">{active.workload}</div>
            </div>
            <Tag tone={active.status === 'alert' ? 'critical' : 'success'}>
              {active.status === 'alert' ? 'Flagged' : 'Healthy'}
            </Tag>
          </div>

          <p className="m-0 text-body leading-[21px] text-ink-muted">{active.summary}</p>

          <div className="border border-border bg-surface-sunken p-[10px]">
            <div className="font-mono text-[10px] uppercase text-ink-muted">Observed execution path</div>
            <div className="mt-[4px] font-mono text-code-sm text-ink">{active.lineage}</div>
          </div>

          <div className="border border-border bg-surface-sunken p-[10px] text-caption text-ink">
            <span className="font-mono text-[10px] uppercase text-warning">Status: </span>
            {active.actionHint}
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
