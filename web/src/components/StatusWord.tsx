import type { ReactNode } from 'react'
import type { ToneOrMuted } from '../domain/sentence'
import { cx } from './cx'
import { knownTone, TEXT_TONE } from './tone'

/**
 * A state as a word in the label style, after a 7px square of the same colour (Settings:36).
 * Without the square it is the word alone, for a list that draws the square in a rail (Health:57).
 * A tone a newer server sends and this interface does not know is drawn muted.
 */
export function StatusWord({ tone, mark = true, children }: { tone: ToneOrMuted; mark?: boolean; children: ReactNode }) {
  const known = knownTone(tone)
  return (
    <span data-tone={known} className={cx('text-label uppercase', TEXT_TONE[known], mark && 'flex items-center gap-[8px]')}>
      {mark && <span aria-hidden="true" className="size-[7px] bg-current" />}
      {children}
    </span>
  )
}
