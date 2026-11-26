import { screen, waitFor, within } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import type { ConsoleClient } from '@/api/client'
import type { components } from '@/api/generated/schema'
import type { DeskApi } from '@/api/pending/desk'
import { createFixtureClient } from '@/fixtures/client'
import { CHECKOUT, LEDGER_EVENTS } from '@/fixtures/ledger-events'
import { TREE } from '@/fixtures/ledger-tree'
import { renderAt } from '@/test/render'
import { grid, rows, SELECTED, shown, withLedger } from '@/test/treeHarness'

type S = components['schemas']

describe('the process tree, under hostile data and odd shapes', () => {
  it('shows hostile text as text', async () => {
    const hostile = { ...TREE.roots[0]!.process, binary: '<img src=x onerror=alert(1)>', args: '<script>1</script>' }
    const client = withLedger({ tree: () => Promise.resolve({ roots: [{ process: hostile, children: [] }], truncated: false }) })
    await renderAt(`/tree/${CHECKOUT}`, client)
    await shown()
    expect(within(grid()).getByText('<img src=x onerror=alert(1)> <script>1</script>')).toBeInTheDocument()
    expect(document.querySelector('main img, main script')).toBeNull()
  })

  it('names bidirectional, line-break and invisible characters everywhere event text is printed', async () => {
    const [RLO, PDF, ZW] = ['\u202e', '\u202c', '\u200b']
    const base = TREE.roots[0]!.process
    const root = { ...base, exec_id: 'root', binary: `/bin/${RLO}evil${PDF}`, args: `--x\ny${ZW}z` }
    const child = {
      ...base,
      exec_id: 'child',
      parent_exec_id: 'root',
      pid: 7,
      binary: '/bin/ls',
      args: '',
      started: '2026-11-25T14:00:00.000Z',
      exited: '2026-11-25T14:00:01.000Z',
      exit_signal: `SIG${ZW}KILL`,
    }
    const entry = {
      ...LEDGER_EVENTS[0]!,
      process: child,
      kind: 'kprobe' as const,
      hook: `hook${RLO}`,
      args: [`arg\n${ZW}`],
      policy: `pol${ZW}icy`,
      action: 'sigkill',
      severity: 'high' as const,
    }
    const base2 = createFixtureClient()
    const client: ConsoleClient = {
      ...base2,
      ledger: {
        ...base2.ledger,
        containers: () => Promise.resolve([{ id: CHECKOUT, name: `web${RLO}app`, image: '' }]),
        tree: () => Promise.resolve({ roots: [{ process: root, children: [{ process: child, children: [] }] }], truncated: false }),
        entries: () => Promise.resolve({ entries: [entry], next: null }),
      },
      desk: { ...base2.desk, forProcess: () => Promise.resolve({ facts: [{ label: `Fa${ZW}ct`, value: `Va${RLO}lue` }] }) },
    }
    await renderAt(`/tree/${CHECKOUT}?process=child`, client)
    await shown()
    const text = document.querySelector('main')!.textContent
    for (const named of [
      '/bin/⟨U+202E⟩evil⟨U+202C⟩ --x\\ny⟨U+200B⟩z',
      'Started by/bin/⟨U+202E⟩evil⟨U+202C⟩, pid 1',
      'Ended14:00:01.000Z, SIG⟨U+200B⟩KILL',
      'hook⟨U+202E⟩ arg\\n⟨U+200B⟩',
      'killed by pol⟨U+200B⟩icy',
      'Fa⟨U+200B⟩ct',
      'Va⟨U+202E⟩lue',
      'in web⟨U+202E⟩app',
    ]) {
      expect(text).toContain(named)
    }
    expect(screen.getByRole('combobox', { name: 'Container' })).toHaveDisplayValue(`web⟨U+202E⟩app, 9c41d07be2a1`)
    expect(text).not.toMatch(/[\u202e\u202c\u200b]/)
  })

  it('names the controls of a container ID the address or the API holds, in the chooser', async () => {
    const odd = 'ab\u202Ecd'
    const client = withLedger({ containers: () => Promise.resolve([{ id: `9c41\u202E00000000`, name: '', image: '' }]) })
    await renderAt(`/tree/${encodeURIComponent(odd)}`, client)
    const chooser = await screen.findByRole('combobox', { name: 'Container' })
    expect([...(chooser as HTMLSelectElement).options].map((o) => o.text)).toEqual(['9c41⟨U+202E⟩0000000', 'ab⟨U+202E⟩cd'])
  })

  it('keeps the command readable in a very deep tree and lets the panel scroll to reach it', async () => {
    const base = TREE.roots[0]!.process
    const chain = (depth: number): S['TreeNode'] => ({
      process: { ...base, exec_id: `d${String(depth)}`, pid: 1000 + depth, binary: `/bin/level-${String(depth)}`, args: '', started: null, exited: null },
      children: depth === 30 ? [] : [chain(depth + 1)],
    })
    await renderAt(`/tree/${CHECKOUT}`, withLedger({ tree: () => Promise.resolve({ roots: [chain(0)], truncated: false }) }))
    await shown()
    const deepest = rows().at(-1)!
    expect(deepest).toHaveAttribute('aria-level', '31')
    const command = within(deepest).getByText('/bin/level-30')
    expect(command).toHaveClass('min-w-[220px]')
    // The grid is as wide as its deepest row needs, not 640px: the padding, the command's floor, the pid and the time.
    expect(Number.parseInt(grid().style.minWidth)).toBeGreaterThanOrEqual(16 + 30 * 28 + 220 + 76 + 100)
  })

  it('keeps the mockup tree within the 666px its panel has at the canvas width, so it does not scroll', async () => {
    await renderAt(SELECTED, createFixtureClient())
    await shown()
    const width = Number.parseInt(grid().style.minWidth)
    expect(width).toBeGreaterThanOrEqual(640)
    expect(width).toBeLessThanOrEqual(666)
  })

  it('says a row has children it shows, and not otherwise', async () => {
    await renderAt(SELECTED, createFixtureClient())
    await shown()
    expect(rows().map((r) => r.getAttribute('aria-expanded'))).toEqual(['true', null, 'true', null, 'true', null, null, null, null])
  })

  it('does not name the case until the desk has answered', async () => {
    let answer: (insight: Awaited<ReturnType<DeskApi['forProcess']>>) => void = () => {}
    const base = createFixtureClient()
    const client = { ...base, desk: { ...base.desk, forProcess: () => new Promise<Awaited<ReturnType<DeskApi['forProcess']>>>((r) => (answer = r)) } }
    await renderAt(SELECTED, client)
    await waitFor(() => expect(grid()).toBeInTheDocument())
    const sentence = () => screen.getByText(/^Processes recorded in/, { selector: 'p' })
    expect(sentence()).toHaveTextContent(/since 13:47, grouped by parent process\.$/)
    answer({ caseLabel: 'case 0142' })
    await waitFor(() => expect(sentence()).toHaveTextContent(/the process in case 0142\.$/))
  })
})
