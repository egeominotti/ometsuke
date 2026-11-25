import type { HTMLAttributes } from 'react'
import type { ToneOrMuted } from '../domain/sentence'
import { Mark, type MarkTone } from './Mark'
import { knownTone } from './tone'

// The hairline behind the mark, drawn as the mockups do: a gradient the width of the line.
const LINE = { background: 'linear-gradient(var(--border), var(--border)) center / 1px 100% no-repeat' }
const STRONG_LINE = { background: 'linear-gradient(var(--live), var(--live)) center / 2px 100% no-repeat' }

/**
 * The cell that joins the rows of a list: a mark on a vertical line that runs the height of the
 * row. `strong` is a stage of the pipeline, a 12px diamond on a 2px `live` line (Health:38).
 * A muted tone, or one a newer server sends and this interface does not know, is the neutral grey.
 */
export function Rail({ tone, strong = false, ...props }: { tone: ToneOrMuted; strong?: boolean } & Omit<HTMLAttributes<HTMLDivElement>, 'children'>) {
  const known = knownTone(tone)
  const mark: MarkTone = known === 'muted' ? 'neutral' : known
  return (
    <div
      aria-hidden="true"
      data-strong={String(strong)}
      className="flex items-center justify-center self-stretch"
      style={strong ? STRONG_LINE : LINE}
      {...props}
    >
      {strong ? <Mark tone={mark} shape="diamond" size={12} /> : <Mark tone={mark} shape="square" size={7} />}
    </div>
  )
}
