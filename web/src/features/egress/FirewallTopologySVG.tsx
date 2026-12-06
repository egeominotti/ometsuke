import type { KeyboardEvent } from 'react'
import { Panel } from '@/components/Panel'
import { printable } from '@/domain/ids'
import {
  destClassMeta,
  type FirewallFlowEdge,
  type FirewallLiveSnapshot,
  type FirewallWorkloadGate,
  formatEndpoint,
  verdictMeta,
} from './firewallModel'

export interface FirewallTopologySVGProps {
  snapshot: FirewallLiveSnapshot
  selectedFlowId: string | undefined
  onSelectFlow: (flow: FirewallFlowEdge) => void
  onSelectWorkload: (name: string) => void
  onSelectDestClass: (destClass: string) => void
}

function activateKey(fn: () => void) {
  return (e: KeyboardEvent<SVGGElement>) => {
    if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); fn() }
  }
}

function truncate(s: string, max: number): string {
  const clean = printable(s)
  return clean.length > max ? clean.slice(0, max - 1) + '…' : clean
}

function rankWorkloads(workloads: FirewallWorkloadGate[]): FirewallWorkloadGate[] {
  return [...workloads]
    .sort((a, b) => {
      const score = (w: FirewallWorkloadGate) =>
        w.blocked * 1000 + w.flagged * 300 + w.flows * 20 + w.rule_count * 5 + (w.mode === 'enforced' ? 40 : 0)
      const d = score(b) - score(a)
      return d !== 0 ? d : a.name.localeCompare(b.name)
    })
    .slice(0, 8)
}

interface DestNode {
  key: string
  endpoint: string
  destClass: string
  verdict: FirewallFlowEdge['verdict']
  hits: number
  flowId: string
}

function pickDestinations(flows: FirewallFlowEdge[]): DestNode[] {
  const map = new Map<string, DestNode>()
  const rank = { blocked: 4, flagged: 3, observed: 2, allowed: 1 } as const
  for (const f of flows) {
    const endpoint = formatEndpoint(f.dest_addr, f.dest_port)
    const key = `${endpoint}|${f.dest_class}`
    const prev = map.get(key)
    if (prev) {
      prev.hits += f.hits
      if (rank[f.verdict] > rank[prev.verdict]) {
        prev.verdict = f.verdict
        prev.flowId = f.id
      }
    } else {
      map.set(key, { key, endpoint, destClass: f.dest_class, verdict: f.verdict, hits: f.hits, flowId: f.id })
    }
  }
  return [...map.values()]
    .sort((a, b) => rank[b.verdict] - rank[a.verdict] || b.hits - a.hits || a.endpoint.localeCompare(b.endpoint))
    .slice(0, 8)
}

/**
 * Interactive 3-zone architectural SVG showing live Workloads & Containers, the eBPF Cgroup
 * Firewall Verdict Gate (diamonds), and Destinations & Listening Endpoints.
 */
export function FirewallTopologySVG({
  snapshot,
  selectedFlowId,
  onSelectFlow,
  onSelectWorkload,
  onSelectDestClass,
}: FirewallTopologySVGProps) {
  const workloads = rankWorkloads(snapshot.workloads)
  const topFlows = snapshot.flows.slice(0, 8)
  const dests = pickDestinations(topFlows)
  const fallbackListeners = dests.length === 0 ? snapshot.listeners.slice(0, 6) : []

  const rowCount = Math.max(workloads.length, topFlows.length, dests.length, fallbackListeners.length, 4)
  const rowH = 46
  const topY = 58
  const height = topY + rowCount * rowH + 22
  const width = 1040

  const wlY = new Map<string, number>()
  workloads.forEach((w, i) => wlY.set(w.name, topY + i * rowH + 18))
  const gateY = new Map<string, number>()
  topFlows.forEach((f, i) => gateY.set(f.id, topY + i * rowH + 18))
  const destY = new Map<string, number>()
  dests.forEach((d, i) => destY.set(d.key, topY + i * rowH + 18))

  return (
    <Panel as="section" scroll label="Live firewall traffic topology diagram" className="dot-grid p-[16px]">
      <svg
        viewBox={`0 0 ${String(width)} ${String(height)}`}
        className="block h-auto min-w-[860px] w-full"
        role="group"
        aria-label="Real-time firewall flow diagram between workloads, eBPF cgroup firewall verdicts, and network destinations"
      >
        {/* Three architectural zones */}
        <rect x={12} y={10} width={296} height={height - 20} className="fill-surface stroke-border" strokeWidth={1} />
        <rect x={354} y={10} width={326} height={height - 20} className="fill-surface-sunken stroke-border" strokeWidth={1} strokeDasharray="4 3" />
        <rect x={726} y={10} width={302} height={height - 20} className="fill-surface stroke-border" strokeWidth={1} />

        <text x={26} y={32} className="fill-live font-mono text-[11px] font-semibold">
          WORKLOADS &amp; CONTAINERS
        </text>
        <text x={368} y={32} className="fill-warning font-mono text-[11px] font-semibold">
          eBPF FIREWALL GATE · VERDICT &amp; POLICY
        </text>
        <text x={740} y={32} className="fill-ink font-mono text-[11px] font-semibold">
          {dests.length > 0 ? 'DESTINATIONS & RISK CLASSES' : 'HOST LISTENING SOCKETS'}
        </text>
        <line x1={12} y1={42} x2={308} y2={42} className="stroke-border" strokeWidth={1} />
        <line x1={354} y1={42} x2={680} y2={42} className="stroke-border" strokeWidth={1} />
        <line x1={726} y1={42} x2={1028} y2={42} className="stroke-border" strokeWidth={1} />

        {/* Verdict-colored Bezier flow paths */}
        {topFlows.map((f) => {
          const wy = wlY.get(f.workload)
          const gy = gateY.get(f.id) ?? topY
          const dKey = `${formatEndpoint(f.dest_addr, f.dest_port)}|${f.dest_class}`
          const dy = destY.get(dKey) ?? topY
          const selected = f.id === selectedFlowId
          const v = verdictMeta(f.verdict)
          const strokeClass = selected || f.verdict === 'blocked' || f.verdict === 'flagged' ? v.stroke : 'stroke-border-strong'
          const strokeW = selected ? 2.2 : f.verdict === 'blocked' ? 1.8 : 1.25
          return (
            <g key={`path-${f.id}`}>
              {wy !== undefined && (
                <path
                  d={`M 296 ${String(wy)} C 326 ${String(wy)}, 340 ${String(gy)}, 368 ${String(gy)}`}
                  fill="none"
                  className={strokeClass}
                  strokeWidth={strokeW}
                  strokeDasharray={f.verdict === 'blocked' ? '5 3' : undefined}
                />
              )}
              <path
                d={`M 666 ${String(gy)} C 696 ${String(gy)}, 710 ${String(dy)}, 738 ${String(dy)}`}
                fill="none"
                className={strokeClass}
                strokeWidth={strokeW}
                strokeDasharray={f.verdict === 'blocked' ? '5 3' : undefined}
              />
            </g>
          )
        })}

        {/* Column 1: Workloads & Containers */}
        {workloads.length === 0 ? (
          <text x={160} y={topY + 40} textAnchor="middle" className="fill-ink-muted font-mono text-[11px]">
            No active workloads observed yet
          </text>
        ) : (
          workloads.map((w, idx) => {
            const y = topY + idx * rowH
            const rail = w.blocked > 0 ? 'fill-danger' : w.flagged > 0 ? 'fill-warning' : w.mode === 'enforced' ? 'fill-success' : 'fill-live'
            const statText = w.blocked > 0 ? `${String(w.blocked)} blk` : w.flagged > 0 ? `${String(w.flagged)} flg` : `${String(w.flows)} hits`
            const statFill = w.blocked > 0 ? 'fill-danger' : w.flagged > 0 ? 'fill-warning' : 'fill-ink-muted'
            return (
              <g key={`wl-${w.key}`} role="button" tabIndex={0} onClick={() => onSelectWorkload(w.name)} onKeyDown={activateKey(() => onSelectWorkload(w.name))} className="cursor-pointer focus-visible:outline focus-visible:outline-2 focus-visible:outline-accent">
                <rect x={24} y={y} width={272} height={36} className="fill-bg stroke-border" strokeWidth={1} />
                <rect x={24} y={y} width={4} height={36} className={rail} />
                <text x={36} y={y + 15} className="fill-ink font-mono text-[12px] font-semibold">
                  {truncate(w.name, 24)}
                </text>
                <text x={36} y={y + 29} className="fill-ink-muted font-mono text-[10px]">
                  {truncate(`${w.kind} · ${w.mode} · ${String(w.rule_count)} rule(s)`, 29)}
                </text>
                <text x={286} y={y + 22} textAnchor="end" className={`${statFill} font-mono text-[10px] font-semibold`}>
                  {statText}
                </text>
              </g>
            )
          })
        )}

        {/* Column 2: eBPF Cgroup Firewall Verdict Gate */}
        {topFlows.length === 0 ? (
          <text x={517} y={topY + 40} textAnchor="middle" className="fill-ink-muted font-mono text-[11px]">
            Watching tcp_connect &amp; socket hooks · 0 flows yet
          </text>
        ) : (
          topFlows.map((f, idx) => {
            const y = topY + idx * rowH
            const selected = f.id === selectedFlowId
            const v = verdictMeta(f.verdict)
            return (
              <g key={`gate-${f.id}`} role="button" tabIndex={0} onClick={() => onSelectFlow(f)} onKeyDown={activateKey(() => onSelectFlow(f))} className="cursor-pointer focus-visible:outline focus-visible:outline-2 focus-visible:outline-accent">
                <rect x={368} y={y} width={298} height={36} className={selected ? 'fill-surface-raised stroke-live' : 'fill-surface stroke-border-strong'} strokeWidth={selected ? 1.8 : 1} />
                <polygon
                  points={`${String(383)},${String(y + 11)} ${String(390)},${String(y + 18)} ${String(383)},${String(y + 25)} ${String(376)},${String(y + 18)}`}
                  className={v.fill}
                />
                <text x={398} y={y + 15} className="fill-ink font-mono text-[11px] font-semibold">
                  {truncate(`${v.label.toUpperCase()} · ${f.policy || f.hook}`, 29)}
                </text>
                <text x={398} y={y + 29} className="fill-ink-muted font-mono text-[10px]">
                  {truncate(`${f.binary} (${String(f.pid)}) · ${f.hook}`, 31)}
                </text>
                <text x={656} y={y + 22} textAnchor="end" className={`${v.text} font-mono text-[11px] font-semibold`}>
                  {`${String(f.hits)}x`}
                </text>
              </g>
            )
          })
        )}

        {/* Column 3: Destinations OR Host Listening Sockets */}
        {dests.length > 0
          ? dests.map((d, idx) => {
              const y = topY + idx * rowH
              const v = verdictMeta(d.verdict)
              const cls = destClassMeta(d.destClass)
              return (
                <g key={`dst-${d.key}`} role="button" tabIndex={0} onClick={() => onSelectDestClass(d.destClass)} onKeyDown={activateKey(() => onSelectDestClass(d.destClass))} className="cursor-pointer focus-visible:outline focus-visible:outline-2 focus-visible:outline-accent">
                  <rect x={738} y={y} width={278} height={36} className="fill-bg stroke-border" strokeWidth={1} />
                  <rect x={738} y={y} width={4} height={36} className={v.fill} />
                  <text x={750} y={y + 15} className="fill-ink font-mono text-[12px] font-semibold">
                    {truncate(d.endpoint, 24)}
                  </text>
                  <text x={750} y={y + 29} className="fill-ink-muted font-mono text-[10px]">
                    {`${cls.label} · ${v.label}`}
                  </text>
                  <text x={1006} y={y + 22} textAnchor="end" className={`${v.text} font-mono text-[10px] font-semibold`}>
                    {`${String(d.hits)} hits`}
                  </text>
                </g>
              )
            })
          : fallbackListeners.map((l, idx) => {
              const y = topY + idx * rowH
              const exposed = l.scope === 'exposed'
              return (
                <g key={`lis-${l.protocol}-${l.local_addr}-${String(l.local_port)}-${String(idx)}`}>
                  <rect x={738} y={y} width={278} height={36} className="fill-bg stroke-border" strokeWidth={1} />
                  <rect x={738} y={y} width={4} height={36} className={exposed ? 'fill-warning' : 'fill-success'} />
                  <text x={750} y={y + 15} className="fill-ink font-mono text-[12px] font-semibold">
                    {truncate(formatEndpoint(l.local_addr, l.local_port), 24)}
                  </text>
                  <text x={750} y={y + 29} className="fill-ink-muted font-mono text-[10px]">
                    {`${printable(l.protocol.toUpperCase())} LISTEN · ${printable(l.scope)}`}
                  </text>
                </g>
              )
            })}
      </svg>
    </Panel>
  )
}
