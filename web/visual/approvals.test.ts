import { existsSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import { approvalCoverage, approvalsFor, loadApprovals, parseApprovals, settleText, type Approval } from './approvals.ts'
import { MOCKUPS } from './sources.ts'
import { diffLines, textLines } from './text.ts'

const SEED = {
  screen: 'ProcessTree.dc.html',
  theme: 'both',
  kind: 'text',
  expected: "4 steps below the container's first process",
  actual: "3 steps below the container's first process",
  reason: 'The interface counts.',
}

describe('approved differences', () => {
  it('parses the file, which starts with the row of reference section 6', () => {
    const approvals = loadApprovals()
    expect(approvals[0]).toMatchObject({ ...SEED, reason: expect.stringContaining('The interface counts') as string })
    for (const a of approvals) expect(existsSync(join(MOCKUPS, a.screen)), a.screen).toBe(true)
  })

  it('rejects an entry with an unknown key, an empty reason or nothing it covers', () => {
    expect(() => parseApprovals([{ ...SEED, note: 'x' }])).toThrow(/0.*note/)
    expect(() => parseApprovals([{ ...SEED, reason: ' ' }])).toThrow(/reason/)
    const bare = { screen: SEED.screen, theme: SEED.theme, kind: SEED.kind, reason: SEED.reason }
    expect(() => parseApprovals([bare])).toThrow(/expected|actual|region/)
    expect(() => parseApprovals([{ ...bare, kind: 'region' }])).toThrow(/region/)
  })

  it('rejects entries that do not fit their kind, theme or screen', () => {
    const region = { x: 0, y: 0, width: 10, height: 10 }
    const bad: unknown[] = [
      { ...SEED, region },
      { ...SEED, kind: 'region', region },
      { ...SEED, kind: 'pixels' },
      { ...SEED, theme: 'dusk' },
      { ...SEED, screen: 'ProcessTreeLight.dc.html' },
      { ...SEED, screen: '' },
      { ...SEED, expected: 4 },
      { screen: SEED.screen, theme: 'dark', kind: 'region', region: { ...region, width: 0 }, reason: 'r' },
      { screen: SEED.screen, theme: 'dark', kind: 'region', region: { ...region, z: 1 }, reason: 'r' },
    ]
    for (const entry of bad) expect(() => parseApprovals([entry]), JSON.stringify(entry)).toThrow()
    expect(() => parseApprovals({})).toThrow(/array/)
    expect(parseApprovals([{ screen: 'Main.dc.html', theme: 'dark', kind: 'region', region, reason: 'r' }])).toHaveLength(1)
  })

  it('sorts out approvals for unknown screens and for screens that have no row yet', () => {
    const list = parseApprovals([SEED, { ...SEED, screen: 'Main.dc.html' }, { ...SEED, screen: 'Mian.dc.html' }])
    const { unknown, pending } = approvalCoverage(list, ['Main.dc.html', 'ProcessTree.dc.html'], ['Main.dc.html'])
    expect(unknown.map((a) => a.screen)).toEqual(['Mian.dc.html'])
    expect(pending.map((a) => a.screen)).toEqual(['ProcessTree.dc.html'])
  })

  it('selects the approvals of a screen and a theme', () => {
    const list = parseApprovals([
      SEED,
      { ...SEED, theme: 'light', screen: 'Main.dc.html' },
      { ...SEED, theme: 'dark', screen: 'Main.dc.html' },
    ])
    expect(approvalsFor(list, 'ProcessTree.dc.html', 'light')).toHaveLength(1)
    expect(approvalsFor(list, 'Main.dc.html', 'light').map((a) => a.theme)).toEqual(['light'])
    expect(approvalsFor(list, 'Events.dc.html', 'dark')).toEqual([])
  })
})

describe('text differences', () => {
  const [seed] = parseApprovals([SEED]) as [Approval]
  const reference = ['Depth', "4 steps below the container's first process", 'Binary on disk']

  it('splits visible text into lines with collapsed whitespace and no empty line', () => {
    expect(textLines('  a \t b \n\n  \n c  d\n')).toEqual(['a b', 'c d'])
  })

  it('finds the lines that are missing and the lines that are extra, in order', () => {
    expect(diffLines(['a', 'b', 'c'], ['a', 'b', 'c'])).toEqual({ missing: [], extra: [] })
    expect(diffLines(['a', 'b', 'c', 'd'], ['a', 'x', 'c', 'd', 'e'])).toEqual({ missing: ['b'], extra: ['x', 'e'] })
    const swapped = diffLines(['a', 'b'], ['b', 'a'])
    expect(swapped.missing).toHaveLength(1)
    expect(swapped.extra).toEqual(swapped.missing)
  })

  it('removes a difference an approval covers', () => {
    const shown = ['Depth', "3 steps below the container's first process", 'Binary on disk']
    expect(settleText(diffLines(reference, shown), [seed])).toEqual({ missing: [], extra: [], stale: [] })
  })

  it('keeps a difference no approval covers', () => {
    const shown = ['Depth', "3 steps below the container's first process", 'Binary in memory']
    expect(settleText(diffLines(reference, shown), [seed])).toEqual({
      missing: ['Binary on disk'],
      extra: ['Binary in memory'],
      stale: [],
    })
  })

  it('reports an approval whose difference did not occur as stale', () => {
    expect(settleText(diffLines(reference, reference), [seed])).toEqual({ missing: [], extra: [], stale: [seed] })
  })
})
