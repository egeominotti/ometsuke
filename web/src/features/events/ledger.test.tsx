import { fireEvent, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ConsoleClient } from '@/api/client'
import type { components } from '@/api/generated/schema'
import { makeEntry } from '@/api/testkit'
import { createFixtureClient } from '@/fixtures/client'
import { FIRST_ENTRY } from '@/fixtures/ledger-events'
import { param, renderAt } from '@/test/render'

type Entry = components['schemas']['Entry']

const EMPTY = 'No entries yet. They appear here as the kernel reports them.'

/** A client whose list of entries is replaced; everything else is the fixtures'. */
function withEntries(entries: ConsoleClient['ledger']['entries']): ConsoleClient {
  const base = createFixtureClient()
  return { ...base, ledger: { ...base.ledger, entries } }
}

const page = (entries: Entry[]) => () => Promise.resolve({ entries, next: null })

const grid = () => screen.getByRole('grid', { name: 'Event ledger' })
/** The ledger's rows without its header row. */
const rows = () => within(grid()).getAllByRole('row').slice(1)
const ledger = () => screen.getByRole('region', { name: 'Ledger' })

async function rowsShown(n: number): Promise<HTMLElement[]> {
  await waitFor(() => expect(rows()).toHaveLength(n))
  return rows()
}

// jsdom lays nothing out; the virtualiser reads the viewport's size from these.
beforeEach(() => {
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(695)
  vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(700)
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('the ledger', () => {
  it('shows the 16 fixture rows, newest first', async () => {
    await renderAt('/events', createFixtureClient())
    const shown = await rowsShown(16)
    expect(shown[0]).toHaveTextContent('14:02:11.482Z')
    expect(shown[15]).toHaveTextContent('13:59:12.004Z')
    expect(grid()).toHaveAttribute('aria-rowcount', '17')
  })

  it('names every column, the two the mockup leaves blank for assistive technology only', async () => {
    await renderAt('/events', createFixtureClient())
    await rowsShown(16)
    const headers = within(grid()).getAllByRole('columnheader')
    expect(headers.map((h) => h.textContent)).toEqual(['Time, UTC', 'Severity mark', 'Severity', 'Kind', 'Process', 'PID', 'Something missing'])
    for (const blank of [headers[1]!, headers[6]!]) expect(blank.firstElementChild).toHaveClass('sr-only')
  })

  it('marks the entry that arrived with its parent missing', async () => {
    await renderAt('/events', createFixtureClient())
    const shown = await rowsShown(16)
    expect(within(shown[5]!).getByRole('img', { name: 'Parent not found in the process cache' })).toBeInTheDocument()
    expect(within(shown[0]!).queryByRole('img')).toBeNull()
  })

  it('counts the rows against the window', async () => {
    await renderAt('/events', createFixtureClient())
    expect(await screen.findByText('16 of 6,180 entries in the last 15 minutes.')).toBeInTheDocument()
  })

  it('names the end of the window when it is not now', async () => {
    const client = { ...createFixtureClient(), now: () => new Date('2026-11-25T15:02:30Z') }
    await renderAt('/events', client)
    expect(await screen.findByText('16 of 6,180 entries in the 15 minutes before 14:02 UTC.')).toBeInTheDocument()
  })

  it('counts only the rows until the window is known', async () => {
    const base = createFixtureClient()
    const client = { ...base, ledger: { ...base.ledger, density: () => new Promise<never>(() => {}) } }
    await renderAt('/events', client)
    expect(await screen.findByText('16 entries.')).toBeInTheDocument()
  })

  it('selects the newest row once when the address names none', async () => {
    const app = await renderAt('/events', createFixtureClient())
    const shown = await rowsShown(16)
    await waitFor(() => expect(shown[0]).toHaveAttribute('aria-selected', 'true'))
    expect(param(app, 'entry')).toBe(FIRST_ENTRY)
    expect(shown[0]).toHaveAttribute('tabindex', '0')
    expect(shown[1]).toHaveAttribute('tabindex', '-1')
  })

  it('moves the selection with a click and with the arrow keys', async () => {
    const app = await renderAt(`/events?entry=${FIRST_ENTRY}`, createFixtureClient())
    let shown = await rowsShown(16)
    await userEvent.click(shown[2]!)
    shown = rows()
    expect(shown[2]).toHaveAttribute('aria-selected', 'true')
    expect(shown[0]).toHaveAttribute('aria-selected', 'false')
    const third = param(app, 'entry')
    expect(third).not.toBe(FIRST_ENTRY)

    fireEvent.keyDown(shown[2]!, { key: 'ArrowDown' })
    await waitFor(() => expect(rows()[3]).toHaveAttribute('aria-selected', 'true'))
    expect(param(app, 'entry')).not.toBe(third)
    expect(rows()[3]).toHaveFocus()

    fireEvent.keyDown(rows()[3]!, { key: 'End' })
    await waitFor(() => expect(rows()[15]).toHaveAttribute('aria-selected', 'true'))
    fireEvent.keyDown(rows()[15]!, { key: 'Home' })
    await waitFor(() => expect(rows()[0]).toHaveAttribute('aria-selected', 'true'))
    expect(param(app, 'entry')).toBe(FIRST_ENTRY)
    fireEvent.keyDown(rows()[0]!, { key: 'ArrowUp' })
    expect(rows()[0]).toHaveAttribute('aria-selected', 'true')
  })

  it('keeps 5,000 rows out of the document but a window of them', async () => {
    const many = Array.from({ length: 5000 }, (_, i) => makeEntry(`m${String(i)}`))
    await renderAt('/events', withEntries(page(many)))
    await waitFor(() => expect(rows().length).toBeGreaterThan(10))
    expect(grid()).toHaveAttribute('aria-rowcount', '5001')
    expect(grid().querySelectorAll('[role="row"]').length).toBeLessThan(100)
  })

  it('unknown kind renders', async () => {
    const odd = makeEntry('odd', {
      kind: 'quantum' as Entry['kind'],
      severity: 'urgent' as Entry['severity'],
      gaps: ['novel' as Entry['gaps'][number]],
    })
    await renderAt('/events', withEntries(page([odd])))
    const [row] = await rowsShown(1)
    expect(row).toHaveTextContent('quantum')
    expect(row).toHaveTextContent('urgent')
    expect(within(row!).getByRole('img', { name: 'novel' })).toBeInTheDocument()
  })

  it('is busy while the first page is read', async () => {
    await renderAt('/events', withEntries(() => new Promise<never>(() => {})))
    expect(ledger().querySelector('[aria-busy="true"]')).not.toBeNull()
  })

  it('offers to try again when the ledger does not answer', async () => {
    let calls = 0
    const entries = () => (++calls <= 2 ? Promise.reject(new Error('down')) : Promise.resolve({ entries: [makeEntry('back')], next: null }))
    await renderAt('/events', withEntries(entries))
    const again = await within(ledger()).findByRole('button', { name: 'Try again' }, { timeout: 2000 })
    expect(within(ledger()).getByRole('alert')).toHaveTextContent('Ometsuke did not answer. Try again.')
    await userEvent.click(again)
    await rowsShown(1)
  })

  it('says so when the ledger is empty', async () => {
    await renderAt('/events', withEntries(page([])))
    expect(await within(ledger()).findByText(EMPTY)).toBeInTheDocument()
  })

  it('asks for older entries when the end is reached', async () => {
    const first = Array.from({ length: 10 }, (_, i) => makeEntry(`n${String(i)}`))
    const older = [makeEntry('old')]
    const entries = vi.fn((q: { before?: string }) =>
      Promise.resolve(q.before === 'cursor' ? { entries: older, next: null } : { entries: first, next: 'cursor' }),
    )
    await renderAt('/events', withEntries(entries))
    await rowsShown(11)
    expect(entries).toHaveBeenCalledWith(expect.objectContaining({ before: 'cursor' }), expect.anything())
  })

  it('selects the newest row again when the address loses its entry', async () => {
    const app = await renderAt('/events?entry=entry-03', createFixtureClient())
    await rowsShown(16)
    await waitFor(() => expect(rows()[2]).toHaveAttribute('aria-selected', 'true'))
    await userEvent.click(within(screen.getByRole('navigation', { name: 'Main' })).getByRole('link', { name: 'Events' }))
    await waitFor(() => expect(param(app, 'entry')).toBe(FIRST_ENTRY))
    expect(rows()[0]).toHaveAttribute('aria-selected', 'true')
    expect(screen.queryByText(EMPTY)).toBeNull()
  })

  it('never counts fewer entries in the window than it shows', async () => {
    const base = createFixtureClient()
    const density = () => base.ledger.density().then((d) => ({ ...d, total: 3 }))
    await renderAt('/events', { ...base, ledger: { ...base.ledger, density } })
    expect(await screen.findByText('16 of 16 entries in the last 15 minutes.')).toBeInTheDocument()
  })

  it('does not claim a row count while older pages remain', async () => {
    const first = Array.from({ length: 10 }, (_, i) => makeEntry(`p${String(i)}`))
    const entries = (q: { before?: string }) =>
      q.before === undefined ? Promise.resolve({ entries: first, next: 'more' }) : new Promise<never>(() => {})
    await renderAt('/events', withEntries(entries))
    await rowsShown(10)
    expect(grid()).toHaveAttribute('aria-rowcount', '-1')
  })

  it('shows control characters in a command line by name', async () => {
    const tricky = makeEntry('t', {
      process: { ...makeEntry('t').process, binary: '/bin/x', args: 'harmless \u202Efdp.exe -- a\tb\u0000c\nd' },
    })
    await renderAt('/events', withEntries(page([tricky])))
    const [row] = await rowsShown(1)
    expect(row).toHaveTextContent('/bin/x harmless ⟨U+202E⟩fdp.exe -- a\\tb⟨U+0000⟩c\\nd')
  })
})

describe('the ledger far from its top', () => {
  const many = Array.from({ length: 5000 }, (_, i) => makeEntry(`m${String(i)}`))

  // jsdom has no scrolling; a test that installs `scrollTo` takes it away again.
  afterEach(() => {
    Reflect.deleteProperty(HTMLElement.prototype, 'scrollTo')
  })

  it('scrolls a row reached with the keyboard to below the sticky header', async () => {
    // The viewport has scrolled to row 100, which sits right under the sticky header.
    vi.spyOn(HTMLElement.prototype, 'scrollTop', 'get').mockReturnValue(3200)
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockReturnValue(32 * 5001)
    const scrollTo = vi.fn()
    HTMLElement.prototype.scrollTo = scrollTo
    await renderAt('/events?entry=m100', withEntries(page(many)))
    await waitFor(() => expect(within(grid()).getByRole('row', { selected: true })).toBeInTheDocument())
    fireEvent.scroll(grid().parentElement!)
    await waitFor(() => expect(rows()[0]).not.toHaveAttribute('aria-rowindex', '2'))
    fireEvent.keyDown(within(grid()).getByRole('row', { selected: true }), { key: 'ArrowUp' })
    // Row 99 starts at 32 + 99 × 32 = 3200; it is scrolled to 32px below the viewport's top.
    await waitFor(() => expect(scrollTo).toHaveBeenCalledWith(expect.objectContaining({ top: 3168 })))
  })

  it('keeps the tab stop on the selected row while it is scrolled out of the window', async () => {
    vi.spyOn(HTMLElement.prototype, 'scrollTop', 'get').mockReturnValue(3200)
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockReturnValue(32 * 5001)
    await renderAt('/events?entry=m4000', withEntries(page(many)))
    await waitFor(() => expect(within(grid()).getByRole('row', { selected: true })).toBeInTheDocument())
    fireEvent.scroll(grid().parentElement!)
    await waitFor(() => expect(rows()[0]).not.toHaveAttribute('aria-rowindex', '2'))
    expect(rows().length).toBeLessThan(100)
    const stops = grid().querySelectorAll('[role="row"][tabindex="0"]')
    expect(stops).toHaveLength(1)
    expect(stops[0]).toHaveAttribute('aria-selected', 'true')
    expect(stops[0]).toHaveAttribute('aria-rowindex', '4002')
  })
})

