import { cx } from '@/components/Primitives'

export type MiniTone = 'live' | 'warning' | 'danger' | 'success'

export const MINI_TONE_STYLES: Record<
  MiniTone,
  { top: string; left: string; right: string; stroke: string; text: string }
> = {
  live: {
    top: 'fill-surface-raised',
    left: 'fill-live',
    right: 'fill-surface-sunken',
    stroke: 'stroke-live',
    text: 'fill-live',
  },
  warning: {
    top: 'fill-warning-soft',
    left: 'fill-warning',
    right: 'fill-surface-raised',
    stroke: 'stroke-warning',
    text: 'fill-warning',
  },
  danger: {
    top: 'fill-danger-soft',
    left: 'fill-danger',
    right: 'fill-surface-raised',
    stroke: 'stroke-danger',
    text: 'fill-danger',
  },
  success: {
    top: 'fill-(--figure-block-top)',
    left: 'fill-success',
    right: 'fill-(--figure-block-side)',
    stroke: 'stroke-success',
    text: 'fill-success',
  },
}

export function MiniIsoMonolith({
  x,
  y,
  title,
  sub,
  tone,
  active,
  blocked,
}: {
  x: number
  y: number
  title: string
  sub: string
  tone: MiniTone
  active: boolean
  blocked?: boolean
}) {
  const p = MINI_TONE_STYLES[tone]
  return (
    <g transform={`translate(${x}, ${y})`}>
      <path d="M0 22 L30 7 L0 -8 L-30 7 Z" className="fill-surface-sunken stroke-border" strokeWidth={1} />
      <path
        d="M-24 1 L0 13 V21 L-24 9 Z"
        className={cx(active ? p.left : 'fill-surface', active ? p.stroke : 'stroke-border-strong')}
        strokeWidth={1.1}
      />
      <path
        d="M24 1 L0 13 V21 L24 9 Z"
        className={cx(active ? p.right : 'fill-surface-sunken', active ? p.stroke : 'stroke-border-strong')}
        strokeWidth={1.1}
      />
      <path
        d="M0 -17 L24 -5 L0 7 L-24 -5 Z"
        className={cx(active ? p.top : 'fill-surface-raised', active ? p.stroke : 'stroke-border-strong')}
        strokeWidth={active ? 1.4 : 1}
        strokeDasharray={blocked ? '4 2' : undefined}
      />
      <path
        d="M-24 -5 L0 7 V13 L-24 1 Z"
        className={cx(active ? p.left : 'fill-surface', active ? p.stroke : 'stroke-border-strong')}
        strokeWidth={1.1}
      />
      <path
        d="M24 -5 L0 7 V13 L24 1 Z"
        className={cx(active ? p.right : 'fill-surface-sunken', active ? p.stroke : 'stroke-border-strong')}
        strokeWidth={1.1}
      />
      {blocked && (
        <g>
          <rect x={-36} y={-37} width={72} height={15} className="fill-danger-soft stroke-danger" strokeWidth={1.1} />
          <text x={0} y={-26} textAnchor="middle" className="fill-danger font-mono text-[8.5px] font-semibold">
            GATE BLOCKED
          </text>
        </g>
      )}
      <text
        x={0}
        y={38}
        textAnchor="middle"
        className={cx('font-mono text-[9.5px] font-semibold', active ? 'fill-ink' : 'fill-ink-muted')}
      >
        {title}
      </text>
      <text x={0} y={50} textAnchor="middle" className="fill-ink-muted font-mono text-[8.5px]">
        {sub}
      </text>
    </g>
  )
}
