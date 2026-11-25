import type { components } from '../api/generated/schema'
import { clockMinutes } from './time'

type Density = components['schemas']['Density']

/** How close to `until` "now" must be for the window to read as the last minutes. */
const NOW_WITHIN_MS = 60_000

/**
 * The window of the counts in words: "In the last 15 minutes" while it ends within a minute of
 * `now`, else "In the 15 minutes before 14:02 UTC". The length is the window's own.
 */
export function windowWords(d: Density, now: Date): string {
  const until = new Date(d.until).getTime()
  const minutes = Math.round((until - new Date(d.from).getTime()) / 60_000)
  if (Math.abs(now.getTime() - until) <= NOW_WITHIN_MS) return `In the last ${String(minutes)} minutes`
  return `In the ${String(minutes)} minutes before ${clockMinutes(d.until)} UTC`
}
