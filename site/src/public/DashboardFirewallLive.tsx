import { useState } from 'react'
import { cx, Tag } from '@/components/Primitives'

interface EgressFlow {
  id: string
  workload: string
  destination: string
  risk: 'approved' | 'flagged'
  y: number
  policyMode: string
  detail: string
  impact: string
}

const EGRESS_FLOWS: EgressFlow[] = [
  {
    id: 'eg-1',
    workload: 'Coding Assistant',
    destination: 'Unknown External Host',
    risk: 'flagged',
    y: 64,
    policyMode: 'Monitor Flagged',
    detail:
      'Outbound connection from an AI coding workspace toward an unclassified external IP outside your approved developer allowlist.',
    impact: 'Blocking this destination affects only the flagged assistant session. Zero customer traffic impacted.',
  },
  {
    id: 'eg-2',
    workload: 'Automation Runner',
    destination: 'Cloud Metadata Endpoint',
    risk: 'flagged',
    y: 146,
    policyMode: 'Monitor Flagged',
    detail:
      'Direct outbound request targeting instance metadata credentials from a non-infrastructure container workload.',
    impact: 'Restricting metadata egress prevents silent token theft while keeping application APIs online.',
  },
  {
    id: 'eg-3',
    workload: 'Web App & API',
    destination: 'Payment & Auth Providers',
    risk: 'approved',
    y: 228,
    policyMode: 'Allowed Baseline',
    detail:
      'Verified production API traffic to expected HTTPS partner endpoints with continuous port and workload attribution.',
    impact: 'Matches approved production egress profile with zero drift detected.',
  },
]

export function DashboardFirewallLive({ onOpenApprovals }: { onOpenApprovals: () => void }) {
  const [activeId, setActiveId] = useState(EGRESS_FLOWS[0].id)
  const [stagedBlockIds, setStagedBlockIds] = useState<string[]>([])
  const active = EGRESS_FLOWS.find((f) => f.id === activeId) ?? EGRESS_FLOWS[0]
  const isStaged = stagedBlockIds.includes(active.id)

  const toggleStage = (id: string) => {
    setStagedBlockIds((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]))
  }

  return (
    <div className="grid grid-cols-1 gap-[16px] lg:grid-cols-12">
      <div className="border border-border bg-surface lg:col-span-8">
        <div className="flex flex-wrap items-center justify-between gap-[8px] border-b border-border bg-surface-sunken px-[14px] py-[8px]">
          <div className="flex items-center gap-[8px]">
            <span aria-hidden="true" className="om-live-dot inline-block h-[7px] w-[7px] bg-live" />
            <span className="font-mono text-label uppercase text-ink">
              FIREWALL LIVE / PER-WORKLOAD OUTBOUND EGRESS GATES
            </span>
          </div>
          <span className="font-mono text-[11px] text-live">MONITOR FIRST / ZERO SILENT LOCKOUTS</span>
        </div>

        <div className="dot-grid p-[14px]">
          <svg
            viewBox="0 0 760 286"
            role="img"
            aria-label="Animated Firewall Live map showing outbound connections from workloads passing through per-workload egress gates to external destinations"
            className="h-auto w-full"
          >
            <rect x="12" y="10" width="210" height="266" className="fill-surface/80 stroke-border" strokeWidth="1" />
            <text x="24" y="28" className="fill-ink-muted font-mono text-[10px] font-semibold">SOURCE WORKLOAD</text>

            <rect x="275" y="10" width="210" height="266" className="fill-surface-sunken/90 stroke-border-strong" strokeWidth="1.2" strokeDasharray="4 3" />
            <text x="287" y="28" className="fill-warning font-mono text-[10px] font-semibold">EGRESS POLICY GATE</text>

            <rect x="538" y="10" width="210" height="266" className="fill-surface/80 stroke-border" strokeWidth="1" />
            <text x="550" y="28" className="fill-ink-muted font-mono text-[10px] font-semibold">DESTINATION CLASS</text>

            {EGRESS_FLOWS.map((flow) => {
              const selected = flow.id === activeId
              const flagged = flow.risk === 'flagged'
              const staged = stagedBlockIds.includes(flow.id)
              const leftLineCls = flagged ? 'om-flow-alert stroke-danger' : 'om-flow-live stroke-success'
              const rightLineCls = staged
                ? 'stroke-border-strong'
                : flagged
                  ? 'om-flow-alert stroke-warning'
                  : 'om-flow-live stroke-success'
              return (
                <g
                  key={flow.id}
                  className="om-iso-layer"
                  data-active={selected}
                  data-dimmed={!selected}
                  onClick={() => setActiveId(flow.id)}
                >
                  <line x1="210" y1={flow.y + 18} x2="287" y2={flow.y + 18} className={leftLineCls} strokeWidth={selected ? 2.4 : 1.6} />
                  <line
                    x1="473"
                    y1={flow.y + 18}
                    x2="550"
                    y2={flow.y + 18}
                    className={rightLineCls}
                    strokeWidth={selected ? 2.4 : 1.6}
                    strokeDasharray={staged ? '2 6' : undefined}
                  />

                  <rect
                    x="24"
                    y={flow.y - 6}
                    width="186"
                    height="48"
                    className={cx('fill-surface-raised', selected ? 'stroke-live' : 'stroke-border-strong')}
                    strokeWidth={selected ? 1.8 : 1.1}
                  />
                  <text x="34" y={flow.y + 14} className="fill-ink font-mono text-[11px] font-semibold">{flow.workload}</text>
                  <text x="34" y={flow.y + 30} className="fill-ink-muted font-mono text-[9.5px]">Outbound TCP / TLS</text>

                  <rect
                    x="287"
                    y={flow.y - 6}
                    width="186"
                    height="48"
                    className={cx(
                      staged
                        ? 'fill-warning-soft stroke-warning'
                        : flagged
                          ? 'fill-danger-soft stroke-danger'
                          : 'fill-success-soft stroke-success',
                    )}
                    strokeWidth={selected ? 1.8 : 1.1}
                  />
                  <text
                    x="297"
                    y={flow.y + 14}
                    className={cx(
                      'font-mono text-[10.5px] font-semibold',
                      staged ? 'fill-warning' : flagged ? 'fill-danger' : 'fill-success',
                    )}
                  >
                    {staged ? 'Staged for Human Seal' : flow.policyMode}
                  </text>
                  <text x="297" y={flow.y + 30} className="fill-ink-muted font-mono text-[9.5px]">
                    {staged ? 'Awaiting operator sign-off' : 'Identity bound rule'}
                  </text>

                  <rect
                    x="550"
                    y={flow.y - 6}
                    width="186"
                    height="48"
                    className={cx('fill-surface', flagged ? 'stroke-danger' : 'stroke-success')}
                    strokeWidth={selected ? 1.8 : 1.1}
                  />
                  <text x="560" y={flow.y + 14} className="fill-ink font-mono text-[10.5px] font-semibold">{flow.destination}</text>
                  <text x="560" y={flow.y + 30} className={cx('font-mono text-[9.5px]', flagged ? 'fill-danger' : 'fill-success')}>
                    {flagged ? 'High risk destination' : 'Approved allowlist'}
                  </text>
                </g>
              )
            })}
          </svg>
        </div>

        <div className="grid grid-cols-3 border-t border-border bg-surface-sunken">
          {EGRESS_FLOWS.map((flow) => (
            <button
              key={flow.id}
              type="button"
              onClick={() => setActiveId(flow.id)}
              className={cx(
                'border-0 border-r border-border px-[12px] py-[8px] text-left font-mono text-[11px] last:border-r-0',
                flow.id === activeId
                  ? 'border-b-2 border-b-live bg-surface-raised font-semibold text-ink'
                  : 'bg-surface text-ink-muted hover:text-ink',
              )}
            >
              {flow.destination}
            </button>
          ))}
        </div>
      </div>

      <div className="flex flex-col justify-between border border-border bg-surface p-[16px] lg:col-span-4">
        <div className="space-y-[12px]">
          <div className="flex items-center justify-between gap-[8px] border-b border-border pb-[10px]">
            <div>
              <div className="font-mono text-label uppercase text-live">Egress Gate Inspector</div>
              <div className="mt-[2px] text-subtitle text-ink">{active.destination}</div>
            </div>
            <Tag tone={active.risk === 'flagged' ? 'critical' : 'success'}>
              {active.risk === 'flagged' ? 'Flagged' : 'Allowed'}
            </Tag>
          </div>

          <p className="m-0 text-body leading-[21px] text-ink-muted">{active.detail}</p>

          <div className="border border-border bg-surface-sunken p-[10px] text-caption text-ink">
            <div className="font-mono text-[10px] uppercase text-success">Impact Preview</div>
            <div className="mt-[3px] text-ink-muted">{active.impact}</div>
          </div>
        </div>

        <div className="mt-[14px] flex flex-wrap gap-[8px] border-t border-border pt-[12px]">
          {active.risk === 'flagged' && (
            <button
              type="button"
              onClick={() => toggleStage(active.id)}
              className="inline-flex h-[34px] items-center border border-warning bg-warning-soft px-[12px] text-label uppercase tracking-[0.06em] text-warning hover:bg-surface-raised rounded-sm"
            >
              {isStaged ? 'Cancel staged block' : 'Stage block for approval'}
            </button>
          )}
          <button
            type="button"
            onClick={onOpenApprovals}
            className="inline-flex h-[34px] items-center bg-accent px-[14px] text-body-strong text-on-accent hover:opacity-90 rounded-sm"
          >
            Approval desk
          </button>
        </div>
      </div>
    </div>
  )
}
