// A fraction of the scale as a percentage, clamped to the scale and free of float noise (0.85 - 0.15).
const pc = (fraction: number): number => Number((Math.min(1, Math.max(0, fraction)) * 100).toFixed(4))
const pct = (fraction: number): string => `${pc(fraction)}%`
const BOUND = 'absolute top-[20px] -translate-x-1/2 font-mono text-[11px] leading-[14px] text-ink-muted'

/**
 * The judge's probability on a scale from 0 to 1 (DecisionDetail:75-84): the uncertain band between
 * the two bounds, a tick at each, and a diamond at the value. It reads as one image.
 */
export function Gauge({ value, low, high }: { value: number; low: number; high: number }) {
  const name = `${value.toFixed(2)} on a scale from 0 to 1. Below ${low.toFixed(2)} is no, above ${high.toFixed(2)} is yes, between them is uncertain.`
  return (
    <div role="img" aria-label={name} className="relative h-[34px]">
      <div className="absolute inset-x-0 top-[6px] box-border h-[8px] border border-border bg-surface-sunken" />
      <div
        data-part="band"
        className="absolute top-[7px] h-[6px] bg-warning-soft"
        style={{ left: pct(low), width: `${Math.max(0, pc(high) - pc(low))}%` }}
      />
      <div className="absolute top-[2px] h-[16px] w-px bg-ink-muted" style={{ left: pct(low) }} />
      <div className="absolute top-[2px] h-[16px] w-px bg-ink-muted" style={{ left: pct(high) }} />
      <div
        data-part="marker"
        className="absolute top-[4px] size-[12px] rotate-45 bg-live"
        style={{ left: `calc(${pct(value)} - 6px)` }}
      />
      <span className={BOUND} style={{ left: pct(low) }}>
        {low.toFixed(2)}
      </span>
      <span
        className="absolute top-[20px] -translate-x-1/2 text-[11px] leading-[14px] text-warning"
        style={{ left: pct((low + high) / 2) }}
      >
        uncertain
      </span>
      <span className={BOUND} style={{ left: pct(high) }}>
        {high.toFixed(2)}
      </span>
    </div>
  )
}
