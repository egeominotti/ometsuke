import { Panel } from '@/components/Panel'
import { printable } from '@/domain/ids'
import type { KernelLiveSnapshot, KernelProcessNode } from './kernelTree'

export interface KernelTopologySVGProps {
  snapshot: KernelLiveSnapshot
  selectedPid: number | undefined
  onSelectPid: (pid: number) => void
  onSelectSubsystem: (sub: string) => void
}

const SUBSYSTEM_ORDER = ['core', 'scheduler', 'workqueue', 'irq', 'rcu', 'memory', 'storage', 'network']

function pickFeaturedUsers(snapshot: KernelLiveSnapshot): KernelProcessNode[] {
  const ranked = [...snapshot.user_nodes].sort((a, b) => {
    const score = (n: KernelProcessNode) =>
      (n.recent_events > 0 ? 1000 + n.recent_events : 0) +
      (n.container_id !== '' ? 400 : 0) +
      (n.subsystem === 'security' ? 300 : 0) +
      (n.subsystem === 'runtime' ? 200 : 0) +
      (n.pid === 1 ? 150 : 0) +
      (n.state === 'R' ? 50 : 0)
    const d = score(b) - score(a)
    return d !== 0 ? d : a.pid - b.pid
  })
  return ranked.slice(0, 8)
}

function truncate(s: string, max: number): string {
  const clean = printable(s)
  return clean.length > max ? clean.slice(0, max - 1) + '…' : clean
}

/**
 * Interactive 3-zone architectural SVG showing live User Space (Ring 3), the Syscall / eBPF
 * Tetragon hook boundary, and Kernel Space (Ring 0 subsystems) with clickable relationship paths.
 */
export function KernelTopologySVG({ snapshot, selectedPid, onSelectPid, onSelectSubsystem }: KernelTopologySVGProps) {
  const users = pickFeaturedUsers(snapshot)

  const kernelCounts = new Map<string, number>()
  for (const kn of snapshot.kernel_nodes) {
    kernelCounts.set(kn.subsystem, (kernelCounts.get(kn.subsystem) ?? 0) + 1)
  }
  const subsystems = SUBSYSTEM_ORDER.filter((s) => kernelCounts.has(s) || snapshot.bridges.some((b) => b.kernel_subsystem === s))
  const finalSubsystems = subsystems.length > 0 ? subsystems : ['core', 'network', 'storage']

  // Aggregate unique top hooks crossing the boundary (at most 8)
  const hookMap = new Map<string, { hook: string; hits: number; subsystem: string; pids: number[] }>()
  for (const br of snapshot.bridges) {
    const existing = hookMap.get(br.hook)
    if (existing) {
      existing.hits += br.hits
      if (!existing.pids.includes(br.pid)) existing.pids.push(br.pid)
    } else {
      hookMap.set(br.hook, { hook: br.hook, hits: br.hits, subsystem: br.kernel_subsystem, pids: [br.pid] })
    }
  }
  const hooks = [...hookMap.values()].sort((a, b) => b.hits - a.hits).slice(0, 8)

  const rowCount = Math.max(users.length, hooks.length, finalSubsystems.length, 4)
  const rowH = 44
  const topY = 58
  const height = topY + rowCount * rowH + 22
  const width = 1040

  const userY = new Map<number, number>()
  users.forEach((u, i) => userY.set(u.pid, topY + i * rowH + 17))
  const hookY = new Map<string, number>()
  hooks.forEach((h, i) => hookY.set(h.hook, topY + i * rowH + 17))
  const subY = new Map<string, number>()
  finalSubsystems.forEach((s, i) => subY.set(s, topY + i * rowH + 17))

  return (
    <Panel as="section" scroll label="Live kernel and user space topology diagram" className="dot-grid p-[16px]">
      <svg
        viewBox={`0 0 ${String(width)} ${String(height)}`}
        className="block h-auto min-w-[860px] w-full"
        role="group"
        aria-label="Real-time relationship diagram between user-space processes, Tetragon eBPF hooks, and Linux kernel-space subsystems"
      >
        {/* Zone headers & dividers */}
        <rect x={12} y={10} width={300} height={height - 20} className="fill-surface stroke-border" strokeWidth={1} />
        <rect x={356} y={10} width={316} height={height - 20} className="fill-surface-sunken stroke-border" strokeWidth={1} strokeDasharray="4 3" />
        <rect x={716} y={10} width={312} height={height - 20} className="fill-surface stroke-border" strokeWidth={1} />

        <text x={26} y={32} className="fill-live font-mono text-[11px] font-semibold">
          USER SPACE · RING 3 (PID 1 TREE)
        </text>
        <text x={370} y={32} className="fill-warning font-mono text-[11px] font-semibold">
          SYSCALL / eBPF BOUNDARY · TETRAGON
        </text>
        <text x={730} y={32} className="fill-ink font-mono text-[11px] font-semibold">
          KERNEL SPACE · RING 0 (PID 2 kthreadd)
        </text>
        <line x1={12} y1={42} x2={312} y2={42} className="stroke-border" strokeWidth={1} />
        <line x1={356} y1={42} x2={672} y2={42} className="stroke-border" strokeWidth={1} />
        <line x1={716} y1={42} x2={1028} y2={42} className="stroke-border" strokeWidth={1} />

        {/* Connectors: User Space -> eBPF Hook -> Kernel Space */}
        {hooks.map((h) => {
          const hy = hookY.get(h.hook) ?? topY
          const sy = subY.get(h.subsystem) ?? topY
          const active = selectedPid !== undefined && h.pids.includes(selectedPid)
          return (
            <g key={`edge-${h.hook}`}>
              {h.pids.map((pid) => {
                const uy = userY.get(pid)
                if (uy === undefined) return null
                return (
                  <path
                    key={`u-${String(pid)}-${h.hook}`}
                    d={`M 300 ${String(uy)} C 330 ${String(uy)}, 342 ${String(hy)}, 372 ${String(hy)}`}
                    fill="none"
                    className={active ? 'stroke-live' : 'stroke-border-strong'}
                    strokeWidth={active ? 2 : 1.2}
                  />
                )
              })}
              <path
                d={`M 656 ${String(hy)} C 686 ${String(hy)}, 698 ${String(sy)}, 730 ${String(sy)}`}
                fill="none"
                className={active ? 'stroke-warning' : 'stroke-border-strong'}
                strokeWidth={active ? 2 : 1.2}
              />
            </g>
          )
        })}

        {/* Column 1: User Space processes */}
        {users.map((u, idx) => {
          const y = topY + idx * rowH
          const selected = u.pid === selectedPid
          const rail = u.recent_events > 0 ? 'fill-warning' : u.container_id !== '' ? 'fill-live' : 'fill-success'
          return (
            <g
              key={`u-${String(u.pid)}`}
              role="button"
              tabIndex={0}
              onClick={() => onSelectPid(u.pid)}
              onKeyDown={(e) => {
                if (e.key === 'Enter' || e.key === ' ') {
                  e.preventDefault()
                  onSelectPid(u.pid)
                }
              }}
              className="cursor-pointer focus-visible:outline focus-visible:outline-2 focus-visible:outline-accent"
            >
              <rect
                x={24}
                y={y}
                width={276}
                height={34}
                className={selected ? 'fill-surface-raised stroke-live' : 'fill-bg stroke-border'}
                strokeWidth={selected ? 1.8 : 1}
              />
              <rect x={24} y={y} width={4} height={34} className={rail} />
              <text x={36} y={y + 15} className="fill-ink font-mono text-[12px] font-semibold">
                {truncate(`${u.name} (${String(u.pid)})`, 26)}
              </text>
              <text x={36} y={y + 28} className="fill-ink-muted font-mono text-[10px]">
                {truncate(u.container !== '' ? `ctr:${u.container}` : u.subsystem, 24)}
              </text>
              {u.recent_events > 0 && (
                <text x={290} y={y + 21} textAnchor="end" className="fill-warning font-mono text-[10px] font-semibold">
                  {`${String(u.recent_events)} ev`}
                </text>
              )}
            </g>
          )
        })}

        {/* Column 2: eBPF / Syscall Hook Boundary */}
        {hooks.length === 0 ? (
          <text x={514} y={topY + 40} textAnchor="middle" className="fill-ink-muted font-mono text-[11px]">
            No recent eBPF hook bridges recorded
          </text>
        ) : (
          hooks.map((h, idx) => {
            const y = topY + idx * rowH
            const active = selectedPid !== undefined && h.pids.includes(selectedPid)
            return (
              <g
                key={`h-${h.hook}`}
                role="button"
                tabIndex={0}
                onClick={() => h.pids[0] !== undefined && onSelectPid(h.pids[0])}
                onKeyDown={(e) => {
                  if ((e.key === 'Enter' || e.key === ' ') && h.pids[0] !== undefined) {
                    e.preventDefault()
                    onSelectPid(h.pids[0])
                  }
                }}
                className="cursor-pointer focus-visible:outline focus-visible:outline-2 focus-visible:outline-accent"
              >
                <rect
                  x={372}
                  y={y}
                  width={284}
                  height={34}
                  className={active ? 'fill-surface-raised stroke-warning' : 'fill-surface stroke-border-strong'}
                  strokeWidth={active ? 1.8 : 1}
                />
                <polygon
                  points={`${String(386)},${String(y + 11)} ${String(392)},${String(y + 17)} ${String(386)},${String(y + 23)} ${String(380)},${String(y + 17)}`}
                  className={active ? 'fill-warning' : 'fill-live'}
                />
                <text x={400} y={y + 16} className="fill-ink font-mono text-[11px] font-semibold">
                  {truncate(h.hook, 28)}
                </text>
                <text x={400} y={y + 28} className="fill-ink-muted font-mono text-[10px]">
                  {`→ kernel:${printable(h.subsystem)} · ${String(h.pids.length)} pid(s)`}
                </text>
                <text x={646} y={y + 21} textAnchor="end" className="fill-live font-mono text-[11px] font-semibold">
                  {`${String(h.hits)}x`}
                </text>
              </g>
            )
          })
        )}

        {/* Column 3: Kernel Space Subsystems */}
        {finalSubsystems.map((sub, idx) => {
          const y = topY + idx * rowH
          const count = kernelCounts.get(sub) ?? 0
          const hookHits = hooks.filter((h) => h.subsystem === sub).reduce((acc, h) => acc + h.hits, 0)
          return (
            <g
              key={`k-${sub}`}
              role="button"
              tabIndex={0}
              onClick={() => onSelectSubsystem(sub)}
              onKeyDown={(e) => {
                if (e.key === 'Enter' || e.key === ' ') {
                  e.preventDefault()
                  onSelectSubsystem(sub)
                }
              }}
              className="cursor-pointer focus-visible:outline focus-visible:outline-2 focus-visible:outline-accent"
            >
              <rect x={730} y={y} width={286} height={34} className="fill-bg stroke-border" strokeWidth={1} />
              <rect x={730} y={y} width={4} height={34} className={hookHits > 0 ? 'fill-warning' : 'fill-border-strong'} />
              <text x={742} y={y + 15} className="fill-ink font-mono text-[12px] font-semibold">
                {`kernel:${printable(sub)}`}
              </text>
              <text x={742} y={y + 28} className="fill-ink-muted font-mono text-[10px]">
                {`${String(count)} ring-0 kernel thread(s)`}
              </text>
              {hookHits > 0 && (
                <text x={1006} y={y + 21} textAnchor="end" className="fill-warning font-mono text-[10px] font-semibold">
                  {`${String(hookHits)} hits`}
                </text>
              )}
            </g>
          )
        })}
      </svg>
    </Panel>
  )
}
