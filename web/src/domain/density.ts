import type { components } from '../api/generated/schema'
import { count } from './ids'
import { clockMinutes, clockSeconds } from './time'

type Density = components['schemas']['Density']

/** How close to `until` "now" must be for the window to read as the last minutes. */
const NOW_WITHIN_MS = 60_000

/**
 * The window of the counts in words: "In the last 15 minutes" if its end is within a
 * minute of now or now is inside the final bucket, else "In the 15 minutes before 14:02 UTC".
 */
export function windowWords(d: Density, now: Date): string {
  const until = new Date(d.until).getTime()
  const minutes = Math.round((until - new Date(d.from).getTime()) / 60_000)
  const span = lengthWords(minutes * 60)
  const remaining = until - now.getTime()
  const finalBucket = d.bucket_seconds * 1000
  if (remaining >= -NOW_WITHIN_MS && remaining <= Math.max(NOW_WITHIN_MS, finalBucket)) {
    return `In the last ${span}`
  }
  return `In the ${span} before ${clockMinutes(d.until)} UTC`
}

/** The most squares a column of the strip holds (Main:33: 84px of 8px squares 2px apart). */
const MOST_SQUARES = 9

export interface DensityColumns {
  /** About how many events one square stands for: 1, 2, 5, 10, 20, 50, 100 and so on. */
  perSquare: number
  /** One per bucket, oldest first: the squares of each class, `high` for high and critical. */
  columns: { routine: number; medium: number; high: number }[]
}

/** 1, 2, 5, 10, 20, 50, ... up to the largest finite number: under a thousand steps, never an endless scale. */
function* steps(): Generator<number> {
  for (let power = 1; Number.isFinite(power); power *= 10) for (const m of [1, 2, 5]) if (Number.isFinite(m * power)) yield m * power
}

/** A count as the strip draws it: one that is not a finite number of 0 or more is no events. */
const events = (n: number): number => (Number.isFinite(n) && n > 0 ? n : 0)

function squaresOf(b: Density['buckets'][number], per: number) {
  return {
    routine: Math.ceil(events(b.low) / per),
    medium: Math.ceil(events(b.medium) / per),
    high: Math.ceil(events(events(b.high) + events(b.critical)) / per),
  }
}

/**
 * The strip's columns: the smallest step of the scale at which the fullest bucket needs at most
 * 9 squares, and each class of each bucket as `ceil(count / perSquare)` squares.
 */
export function densityColumns(d: Density): DensityColumns {
  const fullest = (per: number) =>
    Math.max(0, ...d.buckets.map((b) => {
      const s = squaresOf(b, per)
      return s.routine + s.medium + s.high
    }))
  let perSquare = 1
  for (const step of steps()) {
    perSquare = step
    if (fullest(step) <= MOST_SQUARES) break
  }
  return { perSquare, columns: d.buckets.map((b) => squaresOf(b, perSquare)) }
}

/** The strip's axis: the start of the window, the two thirds between, and its end in UTC. */
export function axisLabels(d: Density): [string, string, string, string] {
  const from = new Date(d.from).getTime()
  const until = new Date(d.until).getTime()
  const span = until - from
  if (!Number.isFinite(from) || !Number.isFinite(span)) return ['—', '—', '—', '—']
  const stamp = span <= 60_000 ? (iso: string) => clockSeconds(iso).slice(0, -1) : clockMinutes
  const at = (share: number) => stamp(new Date(from + span * share).toISOString())
  return [at(0), at(1 / 3), at(2 / 3), `${stamp(d.until)} UTC`]
}

function lengthWords(seconds: number): string {
  if (seconds === 60) return '1 minute'
  if (seconds > 60 && seconds % 60 === 0) return `${String(seconds / 60)} minutes`
  return seconds === 1 ? '1 second' : `${String(seconds)} seconds`
}

/** "Each column is 30 seconds, each square about 50 events." and "each square one event" at 1. */
export function legendWords(bucketSeconds: number, perSquare: number): string {
  const square = perSquare === 1 ? 'one event' : `about ${count(perSquare)} events`
  return `Each column is ${lengthWords(bucketSeconds)}, each square ${square}.`
}

/** "a", "a and b", "a, b and c" */
function listed(items: string[]): string {
  return items.length < 2 ? (items[0] ?? '') : `${items.slice(0, -1).join(', ')} and ${items.at(-1) ?? ''}`
}

/**
 * What the strip draws, in words, for a screen reader: the counts by class, and the columns that
 * hold high or critical events (up to three by name, else how many and the latest). Empty for a
 * window without events, which the sentence above the strip already says.
 */
export function densitySummary(d: Density): string {
  const sum = (pick: (b: Density['buckets'][number]) => number) => d.buckets.reduce((n, b) => n + pick(b), 0)
  const low = sum((b) => events(b.low))
  const medium = sum((b) => events(b.medium))
  const high = sum((b) => events(b.high) + events(b.critical))
  if (low + medium + high === 0) return ''
  const counts = `By severity: ${count(low)} low, ${count(medium)} medium, ${count(high)} high or critical.`
  const loud = d.buckets.filter((b) => events(b.high) + events(b.critical) > 0).map((b) => clockSeconds(b.start))
  if (loud.length === 0) return counts
  const span = `the ${lengthWords(d.bucket_seconds)} from`
  const when = loud.length <= 3 ? `in ${span} ${listed(loud)}` : `in ${String(loud.length)} columns, the latest ${span} ${loud.at(-1) ?? ''}`
  return `${counts} High or critical events came ${when}.`
}
