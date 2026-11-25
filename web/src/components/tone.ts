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

/** The fill of a tone the API sent; a word the table does not hold is drawn muted. */
export function fillTone(tone: string): string {
  return Object.hasOwn(FILL_TONE, tone) ? FILL_TONE[tone as ToneOrMuted] : FILL_TONE.muted
}

/** The text colour of a tone the API sent; a word the table does not hold is drawn muted. */
export function textTone(tone: string): string {
  return Object.hasOwn(TEXT_TONE, tone) ? TEXT_TONE[tone as ToneOrMuted] : TEXT_TONE.muted
}
