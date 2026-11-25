import type { HTMLAttributes, ReactNode } from 'react'
import type { Tone } from '../domain/sentence'
import { cx } from './cx'
import { fillTone } from './tone'

/** The tones of a tag, and two greys: `ink` for the chosen step, `neutral` for a quiet one. */
export type MarkTone = Tone | 'ink' | 'neutral'

/** The fill of a mark: the tones' from tone.ts (a word it does not hold is drawn muted, as `neutral` is). */
function fillOf(tone: MarkTone): string {
  if (tone === 'ink') return 'bg-ink'
  return fillTone(tone === 'neutral' ? 'muted' : tone)
}

const SIDE: Record<7 | 8 | 9 | 12 | 14, string> = {
  7: 'size-[7px]',
  8: 'size-[8px]',
  9: 'size-[9px]',
  12: 'size-[12px]',
  14: 'size-[14px]',
}

export interface MarkProps extends Omit<HTMLAttributes<HTMLSpanElement>, 'children'> {
  tone: MarkTone
  shape: 'square' | 'diamond'
  size: 7 | 8 | 9 | 12 | 14
}

/** A square, or a square turned 45 degrees, in a tone's colour. Decoration only. */
export function Mark({ tone, shape, size, className, ...props }: MarkProps) {
  return (
    <span
      aria-hidden="true"
      data-tone={tone}
      data-shape={shape}
      data-size={size}
      className={cx('inline-block', SIDE[size], fillOf(tone), shape === 'diamond' && 'rotate-45', className)}
      {...props}
    />
  )
}

/**
 * The stream's marker and its word: `Live` (Main:131), or `live, 412 a minute` in mono (Events:28).
 * A stream that is reconnecting takes the `warning` tone.
 */
export function LiveMark({
  mono = false,
  tone = 'live',
  children,
  className,
  ...props
}: { mono?: boolean; tone?: 'live' | 'warning'; children: ReactNode } & HTMLAttributes<HTMLSpanElement>) {
  return (
    <span
      data-mono={String(mono)}
      data-tone={tone}
      className={cx(
        'inline-flex items-center gap-[6px]',
        tone === 'live' ? 'text-live' : 'text-warning',
        mono ? 'font-mono text-code' : 'text-caption font-semibold',
        className,
      )}
      {...props}
    >
      <Mark tone={tone} shape="square" size={7} />
      {children}
    </span>
  )
}
