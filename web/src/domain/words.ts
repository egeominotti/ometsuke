// The only place an API word becomes copy. An unknown word is printed as it came, so a server
// newer than the interface shows its raw word instead of failing.

import { count } from './ids'
import type { Tone } from './sentence'
import { clockMinutes } from './time'

const GAPS: Record<string, string> = {
  truncated: 'Arguments were truncated',
  'parent-missing': 'Parent not found in the process cache',
  'from-procfs': 'Read from procfs at startup, not observed',
  'process-unknown': 'Tetragon did not know this process',
  'read-error': 'Part of the entry could not be read',
}

const ACTIONS: Record<string, { words: string; tone?: Extract<Tone, 'danger'> }> = {
  sigkill: { words: 'Killed the process', tone: 'danger' },
  override: { words: 'Refused the operation', tone: 'danger' },
  signal: { words: 'Sent the process a signal', tone: 'danger' },
  post: { words: 'Recorded it' },
}

const own = <T>(table: Record<string, T>, key: string): T | undefined =>
  Object.hasOwn(table, key) ? table[key] : undefined

/** What was missing from an entry, several gaps joined with "; ". */
export function gapWords(gaps: readonly string[]): string {
  return gaps.map((gap) => own(GAPS, gap) ?? gap).join('; ')
}

/** What the kernel did, as the entry's `action` reports it. No action reads as recorded. */
export function actionWords(action: string): string {
  if (action === '') return 'Recorded it'
  return own(ACTIONS, action)?.words ?? action
}

/** `danger` for an action that stopped something; the words are shown at weight 600 then. */
export function actionTone(action: string): 'danger' | undefined {
  return own(ACTIONS, action)?.tone
}

/** The title of an entry when the language model sent none. */
export function headline(kind: string, hook?: string): string {
  if (kind === 'exec') return 'A program started'
  if (kind === 'exit') return 'A process ended'
  return hook === undefined || hook === '' ? `A ${kind} event` : `A ${kind} event on ${hook}`
}

/** The label of a hook's arguments. */
export function hookArgsLabel(hook: string): string {
  return hook === 'tcp_connect' ? 'Destination' : 'Arguments'
}

/**
 * Where a process stands against the container's first one. The API's `in_init_tree` is the
 * truth: a process outside that lineage (`docker exec`) never reads as below the first process,
 * whatever its place in a tree. With `depth`, its steps below the tree's root (ProcessTree:68); the
 * process tree passes it, Events does not.
 */
export function lineageWords(inInitTree: boolean, depth?: number): string {
  if (!inInitTree) return "Does not descend from the container's first process"
  if (depth === undefined) return "Descends from the container's first process"
  if (depth === 0) return "The container's first process"
  return `${depth === 1 ? '1 step' : `${String(depth)} steps`} below the container's first process`
}

/**
 * How an exited process ended, as its exit code, or undefined when there is no code to show: the
 * process has not exited, the ledger has no code for it, or a signal ended it (Tetragon then
 * reports 0; the signal is shown where the end is, as the tree's Ended row does).
 */
export function exitStatusWords(process: { exit_status: number | null; exit_signal: string }): string | undefined {
  if (process.exit_status === null || process.exit_signal !== '') return undefined
  return String(process.exit_status)
}

const CASE_STATUS: Record<string, { words: string; tone: Extract<Tone, 'warning' | 'info'> }> = {
  waiting: { words: 'Waiting for your seal', tone: 'warning' },
  sealed: { words: 'Sealed', tone: 'info' },
}

/** Where a case stands, as its tag says it: an unknown status is its own word in the neutral tone. */
export function caseStatusLook(status: string): { words: string; tone: Extract<Tone, 'warning' | 'info'> } {
  return own(CASE_STATUS, status) ?? { words: status, tone: 'info' }
}

const STANDING: Record<string, { tone: Extract<Tone, 'success' | 'live' | 'warning' | 'danger'>; filled: boolean }> = {
  enforcing: { tone: 'success', filled: true },
  watching: { tone: 'live', filled: false },
  'partly attached': { tone: 'warning', filled: false },
  'not loaded': { tone: 'danger', filled: false },
  unproven: { tone: 'warning', filled: false },
}

/**
 * The tag of a policy's standing (Policies:84-90): filled green while it enforces, an outline
 * otherwise. The tag prints the word itself; an unknown standing is an outline in the neutral tone.
 */
export function policyStandingLook(standing: string): { tone: Tone; filled: boolean } {
  return own(STANDING, standing) ?? { tone: 'info', filled: false }
}

/** What a stage lost: `0`, or `3 at 13:41` with the minute of the last loss in UTC; a count that is no number is not known. */
export function lostWords(lost: { count: number; at: string | null }): string {
  const n = Number.isFinite(lost.count) ? count(lost.count) : 'not known'
  return lost.at === null ? n : `${n} at ${clockMinutes(lost.at)}`
}

/**
 * The judgment budget used today (Settings:61-62): the words beside the meter, the meter's name,
 * and a tone when the words need one. A share past 100 is said to be over budget, never shown as
 * a full meter alone; a share that is no number, or below 0, is not available.
 */
export function budgetWords(percent: number): { used: string; label: string; tone?: Extract<Tone, 'warning'> | 'muted' } {
  if (!Number.isFinite(percent) || percent < 0) {
    return { used: 'not available', label: 'The share of the daily budget used is not available', tone: 'muted' }
  }
  if (percent > 100) return { used: 'over budget', label: 'More than the daily budget used', tone: 'warning' }
  const n = String(Math.round(percent))
  return { used: `${n}% used`, label: `${n} percent of the daily budget used` }
}
