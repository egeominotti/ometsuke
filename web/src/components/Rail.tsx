import type { HTMLAttributes } from 'react'
import type { Tone } from '../domain/sentence'
import { Mark } from './Mark'

// The hairline behind the mark, drawn as the mockups do: a gradient the width of the line.
const LINE = { background: 'linear-gradient(var(--border), var(--border)) center / 1px 100% no-repeat' }
const STRONG_LINE = { background: 'linear-gradient(var(--live), var(--live)) center / 2px 100% no-repeat' }

/**
 * The cell that joins the rows of a list: a mark on a vertical line that runs the height of the
 * row. `strong` is a stage of the pipeline, a 12px diamond on a 2px `live` line (Health:38).
 */
export function Rail({ tone, strong = false, ...props }: { tone: Tone; strong?: boolean } & Omit<HTMLAttributes<HTMLDivElement>, 'children'>) {
  return (
    <div
      aria-hidden="true"
      data-strong={String(strong)}
      className="flex items-center justify-center self-stretch"
      style={strong ? STRONG_LINE : LINE}
      {...props}
    >
      {strong ? <Mark tone={tone} shape="diamond" size={12} /> : <Mark tone={tone} shape="square" size={7} />}
    </div>
  )
}
