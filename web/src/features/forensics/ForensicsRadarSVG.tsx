import type { components } from '@/api/generated/schema'
import { Panel } from '@/components/Panel'
import { printable } from '@/domain/ids'

type HostForensicsSweep = components['schemas']['HostForensicsSweep']

export interface ForensicsRadarSVGProps {
  sweep: HostForensicsSweep
  onSelectPillar: (pillar: 'taint' | 'persistence' | 'suid' | 'overview') => void
}

/**
 * Architectural 5-pillar DFIR Posture & Integrity Map SVG on dot-grid showing live
 * kernel taint status, hidden PID rootkit cross-view, persistence vectors, SUID surface
 * and loaded modules / eBPF protection coverage.
 */
export function ForensicsRadarSVG({ sweep, onSelectPillar }: ForensicsRadarSVGProps) {
  const suspPersist = sweep.persistence.filter((p) => p.suspicious).length
  const suspSUID = sweep.suid_binaries.filter((s) => s.suspicious).length

  const pillars = [
    {
      id: 'taint' as const,
      title: 'KERNEL INTEGRITY',
      metric: sweep.taint.tainted ? `TAINT ${String(sweep.taint.raw_mask)}` : 'CLEAN (0)',
      sub:
        sweep.taint.flags.length > 0
          ? `${String(sweep.taint.flags.length)} flag(s): ${sweep.taint.flags.map((f) => f.letter).join('')}`
          : 'No kernel taint bits set',
      tone: sweep.taint.flags.some((f) => f.severity === 'high' || f.severity === 'critical')
        ? 'danger'
        : sweep.taint.tainted
          ? 'warning'
          : 'success',
    },
    {
      id: 'taint' as const,
      title: 'HIDDEN PID CROSS-VIEW',
      metric: sweep.hidden_pids.suspicious ? `${String(sweep.hidden_pids.hidden_pids.length)} HIDDEN` : '0 HIDDEN',
      sub: `${String(sweep.hidden_pids.proc_dir_count)} /proc PIDs verified`,
      tone: sweep.hidden_pids.suspicious ? 'danger' : 'success',
    },
    {
      id: 'persistence' as const,
      title: 'PERSISTENCE HUNTERS',
      metric: suspPersist > 0 ? `${String(suspPersist)} FLAGGED` : `${String(sweep.persistence.length)} CLEAN`,
      sub: 'preload · cron · systemd · ssh',
      tone: suspPersist > 0 ? 'danger' : 'live',
    },
    {
      id: 'suid' as const,
      title: 'SUID / PRIV-ESC',
      metric: suspSUID > 0 ? `${String(suspSUID)} CRITICAL` : `${String(sweep.suid_binaries.length)} SCANNED`,
      sub: 'GTFOBins & /tmp SUID check',
      tone: suspSUID > 0 ? 'danger' : 'success',
    },
    {
      id: 'overview' as const,
      title: 'eBPF & MODULES',
      metric: `${String(sweep.active_policies_count)} POLICIES`,
      sub: `${String(sweep.loaded_modules_count)} modules · ${String(sweep.suspicious_modules.length)} anomaly`,
      tone: sweep.suspicious_modules.length > 0 ? 'warning' : 'live',
    },
  ]

  const toneBar = (tone: string) => {
    if (tone === 'danger') return { fill: 'fill-danger', text: 'fill-danger', stroke: 'stroke-danger' }
    if (tone === 'warning') return { fill: 'fill-warning', text: 'fill-warning', stroke: 'stroke-warning' }
    if (tone === 'success') return { fill: 'fill-success', text: 'fill-success', stroke: 'stroke-border' }
    return { fill: 'fill-live', text: 'fill-live', stroke: 'stroke-border' }
  }

  const width = 1040
  const height = 198
  const cardW = 190
  const gap = 14
  const startX = 16

  return (
    <Panel as="section" scroll label="Host DFIR posture and integrity radar" className="dot-grid p-[16px]">
      <svg
        viewBox={`0 0 ${String(width)} ${String(height)}`}
        className="block h-auto min-w-[860px] w-full"
        role="group"
        aria-label={`Host DFIR integrity radar for ${printable(sweep.hostname || 'host')}: risk score ${String(sweep.risk_score)} of 100`}
      >
        <rect x={10} y={8} width={1020} height={182} className="fill-surface stroke-border" strokeWidth={1} />
        <text x={22} y={29} className="fill-live font-mono text-[11px] font-semibold">
          {`DFIR HOST SWEEP · ${printable(sweep.hostname || 'host').toUpperCase()} · LINUX ${printable(sweep.kernel_release || 'replay')}`}
        </text>
        <text x={1016} y={29} textAnchor="end" className={sweep.risk_score > 0 ? 'fill-danger font-mono text-[11px] font-semibold' : 'fill-success font-mono text-[11px] font-semibold'}>
          {`DFIR RISK SCORE ${String(sweep.risk_score)}/100 · ${String(sweep.total_findings)} FINDING(S)`}
        </text>
        <line x1={10} y1={39} x2={1030} y2={39} className="stroke-border" strokeWidth={1} />

        {/* Horizontal connecting integrity spine */}
        <line x1={startX + 40} y1={98} x2={1000} y2={98} className="stroke-border-strong" strokeWidth={1.5} strokeDasharray="3 3" />

        {pillars.map((p, idx) => {
          const x = startX + idx * (cardW + gap)
          const t = toneBar(p.tone)
          return (
            <g
              key={`${p.title}-${String(idx)}`}
              role="button"
              tabIndex={0}
              onClick={() => onSelectPillar(p.id)}
              onKeyDown={(e) => {
                if (e.key === 'Enter' || e.key === ' ') {
                  e.preventDefault()
                  onSelectPillar(p.id)
                }
              }}
              className="cursor-pointer focus-visible:outline focus-visible:outline-2 focus-visible:outline-accent"
            >
              <rect x={x} y={54} width={cardW} height={92} className={`fill-bg ${t.stroke}`} strokeWidth={p.tone === 'danger' ? 1.5 : 1} />
              <rect x={x} y={54} width={cardW} height={4} className={t.fill} />
              <polygon
                points={`${String(x + 16)},${String(70)} ${String(x + 22)},${String(76)} ${String(x + 16)},${String(82)} ${String(x + 10)},${String(76)}`}
                className={t.fill}
              />
              <text x={x + 28} y={80} className="fill-ink-muted font-mono text-[10px] font-semibold">
                {p.title}
              </text>
              <text x={x + 12} y={108} className={`${t.text} font-mono text-[15px] font-semibold`}>
                {p.metric}
              </text>
              <text x={x + 12} y={132} className="fill-ink-muted font-mono text-[10px]">
                {p.sub}
              </text>
            </g>
          )
        })}

        {/* Chain of custody seal footer */}
        <rect x={16} y={158} width={1008} height={24} className="fill-surface-sunken stroke-border" strokeWidth={1} />
        <text x={26} y={174} className="fill-ink-muted font-mono text-[10px]">
          {`CHAIN-OF-CUSTODY SHA-256: ${printable(sweep.chain_hash_sha256)}`}
        </text>
      </svg>
    </Panel>
  )
}
