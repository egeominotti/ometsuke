// The only place an API word becomes copy. An unknown word is printed as it came, so a server
// newer than the interface shows its raw word instead of failing.

import type { Tone } from './sentence'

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

/** Whether a process descends from the container's first one. */
export function lineageWords(inInitTree: boolean): string {
  return inInitTree
    ? "Descends from the container's first process"
    : "Does not descend from the container's first process"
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
