import { Panel } from '@/components/Panel'
import { printable } from '@/domain/ids'
import { formatMemKB, type MemoryRegion, type ProcessMemoryReport, severityTone } from './memoryModel'

export interface MemoryAddressSpaceSVGProps {
  report: ProcessMemoryReport
  selectedStart: string | undefined
  onSelectRegion: (start: string) => void
}

function truncate(s: string, max: number): string {
  const clean = printable(s)
  return clean.length > max ? clean.slice(0, max - 1) + '…' : clean
}

function hexBigInt(raw: string): bigint {
  try {
    return BigInt('0x' + raw.replace(/^0x/iu, ''))
  } catch {
    return 0n
  }
}

function pickLayoutRegions(regions: MemoryRegion[]): MemoryRegion[] {
  const anomalous = regions.filter((r) => r.flags.length > 0)
  const chosen = new Map<string, MemoryRegion>()
  for (const r of anomalous.slice(0, 6)) {
    chosen.set(r.start, r)
  }
  const preferredKinds: MemoryRegion['kind'][] = ['binary', 'heap', 'library', 'anon', 'stack', 'vdso', 'file']
  for (const kind of preferredKinds) {
    for (const r of regions) {
      if (chosen.size >= 10) break
      if (r.kind === kind && !chosen.has(r.start)) {
        chosen.set(r.start, r)
        if (kind !== 'library') break
      }
    }
  }
  for (const r of regions) {
    if (chosen.size >= 10) break
    if (!chosen.has(r.start)) chosen.set(r.start, r)
  }
  return [...chosen.values()].sort((a, b) => {
    const da = hexBigInt(a.start)
    const db = hexBigInt(b.start)
    return da < db ? -1 : da > db ? 1 : 0
  })
}

/**
 * Architectural SVG showing RAM footprint composition (Private Dirty, Private Clean,
 * Shared, Swap) and the 64-bit Virtual Address Space (VMA) band map with clickable
 * anomaly markers for RWX, fileless memfd, anon-exec and deleted mappings.
 */
export function MemoryAddressSpaceSVG({ report, selectedStart, onSelectRegion }: MemoryAddressSpaceSVGProps) {
  const t = report.totals
  const layout = pickLayoutRegions(report.regions)
  const width = 980

  // Proportional memory composition bar segments
  const rawSegments = [
    { id: 'priv-dirty', label: 'Private dirty', kb: t.private_dirty_kb, fill: 'fill-warning' },
    { id: 'priv-clean', label: 'Private clean', kb: t.private_clean_kb, fill: 'fill-live' },
    { id: 'sh-clean', label: 'Shared clean', kb: t.shared_clean_kb, fill: 'fill-success' },
    { id: 'sh-dirty', label: 'Shared dirty', kb: t.shared_dirty_kb, fill: 'fill-danger' },
    { id: 'swap', label: 'Swap', kb: t.swap_kb, fill: 'fill-border-strong' },
  ].filter((s) => s.kb > 0)
  const segTotal = rawSegments.reduce((acc, s) => acc + s.kb, 0)
  const barX = 24
  const barW = 932

  const minSliceW = 8
  const reservedW = rawSegments.length * minSliceW
  const flexW = Math.max(0, barW - reservedW)
  const barSlices = rawSegments.reduce<Array<{ id: string; label: string; kb: number; fill: string; x: number; w: number }>>(
    (acc, seg, idx) => {
      const prev = acc[acc.length - 1]
      const x = prev ? prev.x + prev.w : barX
      const remaining = barX + barW - x
      const remainingMin = (rawSegments.length - 1 - idx) * minSliceW
      const isLast = idx === rawSegments.length - 1
      const targetW = isLast ? remaining : minSliceW + (segTotal > 0 ? Math.round((seg.kb / segTotal) * flexW) : 0)
      const w = isLast ? Math.max(0, remaining) : Math.max(minSliceW, Math.min(targetW, remaining - remainingMin))
      if (w > 0) acc.push({ ...seg, x, w })
      return acc
    },
    [],
  )

  const bandY = 148
  const bandW = layout.length > 0 ? Math.floor(barW / layout.length) - 6 : 120
  const height = 292

  return (
    <Panel as="section" scroll label="Process virtual address space and memory composition map" className="dot-grid p-[16px]">
      <svg
        viewBox={`0 0 ${String(width)} ${String(height)}`}
        className="block h-auto min-w-[780px] w-full"
        role="group"
        aria-label={`Virtual memory layout and RAM composition for ${printable(report.name)} PID ${String(report.pid)}`}
      >
        {/* Top frame: Physical RAM & Footprint composition */}
        <rect x={12} y={10} width={956} height={98} className="fill-surface stroke-border" strokeWidth={1} />
        <text x={24} y={30} className="fill-live font-mono text-[11px] font-semibold">
          {`MEMORY COMPOSITION · ${printable(report.name.toUpperCase())} (PID ${String(report.pid)})`}
        </text>
        <text x={956} y={30} textAnchor="end" className="fill-ink-muted font-mono text-[11px]">
          {`RSS ${formatMemKB(t.rss_kb)} · PSS ${formatMemKB(t.pss_kb)} · VmSize ${formatMemKB(t.vm_size_kb)} · Anon ${formatMemKB(t.anon_kb)}`}
        </text>
        <line x1={12} y1={40} x2={968} y2={40} className="stroke-border" strokeWidth={1} />

        <rect x={barX} y={52} width={barW} height={22} className="fill-surface-sunken stroke-border" strokeWidth={1} />
        {barSlices.length === 0 ? (
          <text x={barX + barW / 2} y={67} textAnchor="middle" className="fill-ink-muted font-mono text-[10px]">
            {report.maps_readable ? 'No smaps_rollup counters reported for this PID' : 'smaps_rollup unavailable in replay or restricted /proc'}
          </text>
        ) : (
          barSlices.map((s) => <rect key={s.id} x={s.x} y={52} width={s.w} height={22} className={s.fill} />)
        )}

        {/* Legend row */}
        {rawSegments.map((s, idx) => {
          const lx = 24 + idx * 184
          return (
            <g key={`leg-${s.id}`}>
              <rect x={lx} y={84} width={9} height={9} className={s.fill} />
              <text x={lx + 15} y={92} className="fill-ink-muted font-mono text-[10px]">
                {`${s.label}: ${formatMemKB(s.kb)}`}
              </text>
            </g>
          )
        })}

        {/* Bottom frame: 64-bit Virtual Address Space (VMA Map) */}
        <rect x={12} y={120} width={956} height={162} className="fill-surface stroke-border" strokeWidth={1} />
        <text x={24} y={139} className="fill-warning font-mono text-[11px] font-semibold">
          VIRTUAL ADDRESS SPACE (VMA BANDS · LOW 0x0000… → HIGH 0x7FFF…)
        </text>
        <text x={956} y={139} textAnchor="end" className="fill-ink-muted font-mono text-[11px]">
          {`${String(report.regions.length)} mapped region(s) · click any segment to inspect`}
        </text>

        {/* Address spine */}
        <line x1={24} y1={242} x2={956} y2={242} className="stroke-border-strong" strokeWidth={1.5} />

        {layout.length === 0 ? (
          <text x={490} y={200} textAnchor="middle" className="fill-ink-muted font-mono text-[11px]">
            {report.maps_readable ? 'No virtual memory areas found.' : 'Live /proc/<pid>/maps unavailable (replay mode or requires CAP_SYS_PTRACE).'}
          </text>
        ) : (
          layout.map((r, idx) => {
            const x = barX + idx * (bandW + 6)
            const selected = r.start === selectedStart
            const flagged = r.flags.length > 0
            const st = severityTone(r.severity)
            const barClass = flagged
              ? st.fillClass
              : r.executable
                ? 'fill-live'
                : r.kind === 'heap' || r.kind === 'stack'
                  ? 'fill-success'
                  : 'fill-border-strong'
            const label = r.pathname !== '' ? r.pathname.split('/').pop() || r.pathname : `[${r.kind}]`
            return (
              <g
                key={`vma-${r.start}`}
                role="button"
                tabIndex={0}
                onClick={() => onSelectRegion(r.start)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter' || e.key === ' ') {
                    e.preventDefault()
                    onSelectRegion(r.start)
                  }
                }}
                className="cursor-pointer focus-visible:outline focus-visible:outline-2 focus-visible:outline-accent"
              >
                <rect
                  x={x}
                  y={bandY + 6}
                  width={bandW}
                  height={76}
                  className={selected ? 'fill-surface-raised stroke-live' : flagged ? 'fill-surface-sunken stroke-danger' : 'fill-bg stroke-border'}
                  strokeWidth={selected ? 1.8 : flagged ? 1.4 : 1}
                />
                <rect x={x} y={bandY + 6} width={bandW} height={5} className={barClass} />
                {flagged && (
                  <polygon
                    points={`${String(x + bandW - 10)},${String(bandY + 18)} ${String(x + bandW - 5)},${String(bandY + 23)} ${String(x + bandW - 10)},${String(bandY + 28)} ${String(x + bandW - 15)},${String(bandY + 23)}`}
                    className={st.fillClass}
                  />
                )}
                <text x={x + 6} y={bandY + 25} className="fill-ink font-mono text-[10px] font-semibold">
                  {truncate(r.perms, 6)}
                </text>
                <text x={x + 6} y={bandY + 41} className="fill-ink font-mono text-[10px]">
                  {truncate(label, Math.max(8, Math.floor(bandW / 7)))}
                </text>
                <text x={x + 6} y={bandY + 56} className="fill-ink-muted font-mono text-[9px]">
                  {formatMemKB(r.size_kb)}
                </text>
                <text x={x + 6} y={bandY + 72} className={flagged ? 'fill-danger font-mono text-[9px] font-semibold' : 'fill-ink-muted font-mono text-[9px]'}>
                  {flagged ? truncate(r.flags[0] ?? 'flag', 11) : r.kind}
                </text>
                {/* Drop tick onto address spine */}
                <line
                  x1={x + Math.floor(bandW / 2)}
                  y1={bandY + 82}
                  x2={x + Math.floor(bandW / 2)}
                  y2={242}
                  className={flagged ? 'stroke-danger' : selected ? 'stroke-live' : 'stroke-border-strong'}
                  strokeWidth={flagged || selected ? 1.5 : 1}
                />
                <text x={x + Math.floor(bandW / 2)} y={260} textAnchor="middle" className="fill-ink-muted font-mono text-[9px]">
                  {`0x${r.start.slice(0, 6)}`}
                </text>
              </g>
            )
          })
        )}
      </svg>
    </Panel>
  )
}
