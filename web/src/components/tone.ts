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
