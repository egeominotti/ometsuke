/* The differences the maintainer approved (reference section 6), read from approved-differences.json. */
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import type { Region } from './compare.ts'
import { isLightTwin, type Theme } from './sources.ts'
import type { TextDiff } from './text.ts'

export interface Approval {
  screen: string
  theme: Theme | 'both'
  kind: 'text' | 'region'
  expected?: string
  actual?: string
  region?: Region
  reason: string
}

const KEYS = ['screen', 'theme', 'kind', 'expected', 'actual', 'region', 'reason']
const REGION_KEYS = ['x', 'y', 'width', 'height']
const SCREEN = /^[A-Z][A-Za-z0-9]*\.dc\.html$/

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function region(value: unknown, problem: (m: string) => never): Region {
  if (!isRecord(value)) return problem('region must be an object')
  for (const key of Object.keys(value)) if (!REGION_KEYS.includes(key)) problem(`region has the unknown key ${key}`)
  const [x, y, width, height] = REGION_KEYS.map((key) => value[key])
  const whole = (n: unknown, least: number): n is number => typeof n === 'number' && Number.isInteger(n) && n >= least
  if (!whole(x, 0) || !whole(y, 0) || !whole(width, 1) || !whole(height, 1)) {
    return problem('region needs whole x and y of 0 or more and a width and height of 1 or more')
  }
  return { x, y, width, height }
}

function approval(entry: unknown, index: number): Approval {
  const problem = (message: string): never => {
    throw new Error(`approved-differences.json, entry ${String(index)}: ${message}`)
  }
  if (!isRecord(entry)) return problem('not an object')
  for (const key of Object.keys(entry)) if (!KEYS.includes(key)) problem(`unknown key ${key}`)
  const { screen, theme, kind, expected, actual, reason } = entry
  if (typeof screen !== 'string' || !SCREEN.test(screen) || isLightTwin(screen)) {
    problem('screen must name a mockup file such as "Main.dc.html", not its Light twin')
  }
  if (theme !== 'dark' && theme !== 'light' && theme !== 'both') problem('theme must be dark, light or both')
  if (typeof reason !== 'string' || reason.trim() === '') problem('reason must say why')
  for (const [key, text] of [['expected', expected], ['actual', actual]] as const) {
    if (text !== undefined && (typeof text !== 'string' || text.trim() === '')) problem(`${key} must be a line of text`)
  }
  const result = { screen, theme, kind, reason } as Approval
  if (kind === 'text') {
    if (expected === undefined && actual === undefined) problem('a text approval needs expected or actual')
    if (entry.region !== undefined) problem('a text approval takes no region')
    if (expected !== undefined) result.expected = expected as string
    if (actual !== undefined) result.actual = actual as string
  } else if (kind === 'region') {
    if (entry.region === undefined) problem('a region approval needs a region')
    if (expected !== undefined || actual !== undefined) problem('a region approval takes no expected or actual')
    result.region = region(entry.region, problem)
  } else {
    problem('kind must be text or region')
  }
  return result
}

/** The approvals of a parsed file; an entry that is not well formed throws, naming its index. */
export function parseApprovals(json: unknown): Approval[] {
  if (!Array.isArray(json)) throw new Error('approved-differences.json must hold an array')
  return json.map(approval)
}

export function loadApprovals(): Approval[] {
  return parseApprovals(JSON.parse(readFileSync(join(import.meta.dirname, 'approved-differences.json'), 'utf8')))
}

/**
 * Approvals that no screen test checks: for a screen that is not a mockup (an error), and for a
 * mockup that has no row in `screens` yet (pending until its task adds the row).
 */
export function approvalCoverage(list: Approval[], mockups: string[], rows: string[]): { unknown: Approval[]; pending: Approval[] } {
  return {
    unknown: list.filter((a) => !mockups.includes(a.screen)),
    pending: list.filter((a) => mockups.includes(a.screen) && !rows.includes(a.screen)),
  }
}

export function approvalsFor(list: Approval[], screen: string, theme: Theme): Approval[] {
  return list.filter((a) => a.screen === screen && (a.theme === theme || a.theme === 'both'))
}

/** The differences no text approval covers, and the text approvals whose difference did not occur. */
export function settleText(diff: TextDiff, approvals: Approval[]): TextDiff & { stale: Approval[] } {
  const missing = [...diff.missing]
  const extra = [...diff.extra]
  const stale: Approval[] = []
  for (const a of approvals.filter((x) => x.kind === 'text')) {
    const m = a.expected === undefined ? -1 : missing.indexOf(a.expected)
    const e = a.actual === undefined ? -1 : extra.indexOf(a.actual)
    if ((a.expected !== undefined && m < 0) || (a.actual !== undefined && e < 0)) {
      stale.push(a)
      continue
    }
    if (m >= 0) missing.splice(m, 1)
    if (e >= 0) extra.splice(e, 1)
  }
  return { missing, extra, stale }
}
