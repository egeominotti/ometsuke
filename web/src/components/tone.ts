import type { ToneOrMuted } from '../domain/sentence'

// Every class is written whole so Tailwind finds it.
export const TEXT_TONE: Record<ToneOrMuted, string> = {
  danger: 'text-danger',
  warning: 'text-warning',
  info: 'text-info',
  live: 'text-live',
  success: 'text-success',
  muted: 'text-ink-muted',
}

export const FILL_TONE: Record<ToneOrMuted, string> = {
  danger: 'bg-danger',
  warning: 'bg-warning',
  info: 'bg-info',
  live: 'bg-live',
  success: 'bg-success',
  muted: 'bg-border-strong',
}

/** A tone the API sent, or `muted` for a word the tables do not hold (a newer server's, or `constructor`). */
export function knownTone(tone: string): ToneOrMuted {
  return Object.hasOwn(TEXT_TONE, tone) ? (tone as ToneOrMuted) : 'muted'
}

/** The fill of a tone the API sent; a word the table does not hold is drawn muted. */
export function fillTone(tone: string): string {
  return FILL_TONE[knownTone(tone)]
}

/** The text colour of a tone the API sent; a word the table does not hold is drawn muted. */
export function textTone(tone: string): string {
  return TEXT_TONE[knownTone(tone)]
}
