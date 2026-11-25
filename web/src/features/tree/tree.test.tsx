import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import type { ConsoleClient } from '@/api/client'
import type { components } from '@/api/generated/schema'
import { createUnavailable } from '@/api/unavailable'
import type { DeskApi } from '@/api/pending/desk'
import { createFixtureClient } from '@/fixtures/client'
import { CHECKOUT, LEDGER_EVENTS } from '@/fixtures/ledger-events'
import { KILLED_EXEC_ID, TREE } from '@/fixtures/ledger-tree'
import { param, renderAt } from '@/test/render'

type S = components['schemas']

const SELECTED = `/tree/${CHECKOUT}?process=${encodeURIComponent(KILLED_EXEC_ID)}`

const grid = () => screen.getByRole('treegrid', { name: 'Process lineage' })
const rows = () => within(grid()).getAllByRole('row')
const aside = () => screen.getByRole('complementary', { name: 'Selected process' })

/** Waits until the tree and the aside have what they need. */
async function shown(): Promise<void> {
  await waitFor(() => expect(grid()).toBeInTheDocument())
  await waitFor(() => expect(document.querySelector('[aria-busy="true"]')).toBeNull())
}

function withLedger(over: Partial<ConsoleClient['ledger']>): ConsoleClient {
  const base = createFixtureClient()
  return { ...base, ledger: { ...base.ledger, ...over } }
}

const without = (desk: DeskApi): ConsoleClient => ({ ...createFixtureClient(), desk })

describe('the process tree', () => {
  it('draws the fixture forest, the lit path and the collapsed runs', async () => {
    await renderAt(SELECTED, createFixtureClient())
    await shown()
    expect(rows()).toHaveLength(9)
    const box = within(grid())
    expect(box.getByText('/usr/bin/node /app/healthcheck.js 31 runs, one every 30 s')).toBeInTheDocument()
    expect(box.getByText('13:47 on')).toBeInTheDocument()
    expect(box.getByText('before 13:47')).toBeInTheDocument()
    expect(box.getByText('not observed')).toBeInTheDocument()
    const lit = rows().filter((r) => r.hasAttribute('data-on-path'))
    expect(lit.map((r) => r.getAttribute('aria-level'))).toEqual(['1', '2', '3', '4'])
    expect(lit.map((r) => within(r).getByText(/^pid /).textContent)).toEqual(['pid 1', 'pid 52699', 'pid 52707', 'pid 52714'])
    expect(rows().map((r) => r.getAttribute('aria-level'))).toEqual(['1', '2', '2', '3', '3', '4', '4', '4', '4'])
    const selected = rows().filter((r) => r.getAttribute('aria-selected') === 'true')
    expect(selected).toHaveLength(1)
    expect(selected[0]).toHaveTextContent('pid 52714')
  })

  it('writes the sentence with the case, the container and the first observed start', async () => {
    await renderAt(SELECTED, createFixtureClient())
    await shown()
    const sentence = screen.getByText(/^Everything that ran in/, { selector: 'p' })
    expect(sentence).toHaveTextContent(
      'Everything that ran in checkout-api since 13:47, by who started what. The lit path leads to the process in case 0142.',
    )
    expect(screen.getByRole('combobox', { name: 'Container' })).toHaveDisplayValue('checkout-api, 9c41d07be2a1')
  })

  it('shows the selected process, what it did and where to go', async () => {
    await renderAt(SELECTED, createFixtureClient())
    await shown()
    const box = within(aside())
    expect(box.getByText('critical')).toBeInTheDocument()
    expect(box.getByText('pid 52714, lived 2 ms')).toBeInTheDocument()
    expect(box.getByText('/tmp/.x/kworkerd --pool 203.0.113.7:4444')).toBeInTheDocument()
    expect(box.getByText('Started').nextElementSibling).toHaveTextContent('14:02:11.480Z')
    expect(box.getByText('Ended').nextElementSibling).toHaveTextContent('14:02:11.482Z, SIGKILL')
    expect(box.getByText('Started by').nextElementSibling).toHaveTextContent('/bin/sh, pid 52707')
    expect(box.getByText("3 steps below the container's first process")).toBeInTheDocument()
    expect(box.getByText('Binary on disk').nextElementSibling).toHaveTextContent('Written 0.36 s before it ran, by curl')
    expect(box.getByText('No')).toHaveClass('text-danger')
    const did = box.getByText('What it did').nextElementSibling as HTMLElement
    expect(did.textContent).toBe('14:02:11.480Zexec14:02:11.482Ztcp_connect 203.0.113.7:444414:02:11.482Zkilled by tmp-binary-connect')
    expect(within(did).getByText('killed by tmp-binary-connect')).toHaveClass('text-danger')
    expect(box.getByRole('link', { name: 'Read the case' })).toHaveAttribute('href', '/decisions/0142')
    expect(box.getByRole('link', { name: 'Its entries in the ledger' })).toHaveAttribute('href', `/events?container=${CHECKOUT}`)
  })

  it('leaves out what the desk does not say', async () => {
    await renderAt(SELECTED, without(createUnavailable<DeskApi>('decisions')))
    await shown()
    const box = within(aside())
    expect(box.queryByText('Binary on disk')).toBeNull()
    expect(box.queryByText('In the image')).toBeNull()
    expect(box.queryByRole('link', { name: 'Read the case' })).toBeNull()
    expect(box.getByRole('link', { name: 'Its entries in the ledger' })).toBeInTheDocument()
    expect(screen.getByText(/^Everything that ran in/, { selector: 'p' })).toHaveTextContent(/The lit path leads to the selected process\.$/)
  })

  it('says how deep the first process and its children are, and that a process still runs', async () => {
    const user = userEvent.setup()
    await renderAt(`/tree/${CHECKOUT}`, createFixtureClient())
    await shown()
    expect(within(aside()).getByText('Select a process to see what it did.')).toBeInTheDocument()
    expect(screen.getByText(/^Everything that ran in/, { selector: 'p' })).not.toHaveTextContent('lit path')
    await user.click(rows()[0]!)
    expect(within(aside()).getByText("The container's first process")).toBeInTheDocument()
    expect(within(aside()).getByText('pid 1, still running')).toBeInTheDocument()
    expect(within(aside()).queryByText('Ended')).toBeNull()
    expect(within(aside()).getByText('Started by').nextElementSibling).toHaveTextContent('unknown')
    await user.click(rows()[2]!)
    expect(within(aside()).getByText("1 step below the container's first process")).toBeInTheDocument()
  })

  it('moves the selection with the arrow keys and writes it to the address', async () => {
    const user = userEvent.setup()
    const rendered = await renderAt(SELECTED, createFixtureClient())
    await shown()
    rows().at(-1)!.focus()
    await user.keyboard('{ArrowUp}')
    expect(param(rendered, 'process')).toBe(TREE.roots[0]!.children.at(-1)!.children[1]!.children[2]!.process.exec_id)
    expect(rows().at(-2)).toHaveAttribute('aria-selected', 'true')
    expect(rows().at(-2)).toHaveFocus()
    await user.keyboard('{ArrowDown}')
    expect(rows().at(-1)).toHaveAttribute('aria-selected', 'true')
    // The runs row is not a process: the arrow steps over it.
    rows()[2]!.focus()
    await user.keyboard('{ArrowUp}')
    expect(rows()[0]).toHaveAttribute('aria-selected', 'true')
  })

  it('selects on Enter and on a click', async () => {
    const user = userEvent.setup()
    const rendered = await renderAt(`/tree/${CHECKOUT}`, createFixtureClient())
    await shown()
    await user.click(rows()[3]!)
    expect(param(rendered, 'process')).toBe(TREE.roots[0]!.children.at(-1)!.children[0]!.process.exec_id)
    rows()[4]!.focus()
    await user.keyboard('{Enter}')
    expect(rows()[4]).toHaveAttribute('aria-selected', 'true')
  })

  it('says when the tree stopped short', async () => {
    const tree = withLedger({ tree: () => Promise.resolve({ ...TREE, truncated: true }) })
    await renderAt(SELECTED, tree)
    await shown()
    expect(screen.getByText('This container has more processes than the tree holds; the oldest were left out.')).toBeInTheDocument()

  })

  it('stops reading at 2,000 entries and says so', async () => {
    // A ledger that never ends: pages of 500 until 2,000 entries are read.
    const reads: (string | undefined)[] = []
    const endless = withLedger({
      entries: (q) => {
        reads.push(q.before)
        const at = Number(q.before ?? 0)
        const entries: S['Entry'][] = Array.from({ length: q.limit ?? 0 }, (_, i) => ({ ...LEDGER_EVENTS[0]!, id: `e-${String(at + i)}` }))
        return Promise.resolve({ entries, next: String(at + entries.length) })
      },
    })
    await renderAt(SELECTED, endless)
    await shown()
    expect(reads).toEqual([undefined, '500', '1000', '1500'])
    expect(screen.getByText('Only the latest 2,000 entries of this container were read; older marks may be missing.')).toBeInTheDocument()
  })

  it('explains the process that was read from procfs', async () => {
    await renderAt(SELECTED, createFixtureClient())
    await shown()
    expect(
      screen.getByText('The first process was already running when Tetragon started, so its start was read from procfs, not observed.'),
    ).toBeInTheDocument()
  })

  it('opens the first container from /tree', async () => {
    const rendered = await renderAt('/tree', createFixtureClient())
    await waitFor(() => expect(rendered.location().pathname).toBe(`/tree/${CHECKOUT}`))
    await shown()
  })

  it('says there is no container when the ledger has none', async () => {
    await renderAt('/tree', withLedger({ containers: () => Promise.resolve([]) }))
    expect(await screen.findByText('No container has run anything yet.')).toBeInTheDocument()
  })

  it('names an unnamed container by its short ID and changes container from the select', async () => {
    const user = userEvent.setup()
    const containers = [{ id: CHECKOUT, name: '', image: '' }, { id: 'b'.repeat(32), name: 'billing-worker', image: '' }]
    const rendered = await renderAt(`/tree/${CHECKOUT}`, withLedger({ containers: () => Promise.resolve(containers) }))
    await shown()
    const select = screen.getByRole('combobox', { name: 'Container' })
    expect(within(select).getAllByRole('option').map((o) => o.textContent)).toEqual(['9c41d07be2a1', 'billing-worker, bbbbbbbbbbbb'])
    await user.selectOptions(select, 'billing-worker, bbbbbbbbbbbb')
    expect(rendered.location().pathname).toBe(`/tree/${'b'.repeat(32)}`)
    expect(rendered.location().search).toBe('')
  })

  it('draws a container that has run nothing', async () => {
    const quiet = withLedger({ tree: () => Promise.resolve({ roots: [], truncated: false }) })
    await renderAt(`/tree/${CHECKOUT}`, quiet)
    expect(await screen.findByText('No process has been recorded in this container yet.')).toBeInTheDocument()
  })

  it('draws the loading state while the tree is read', async () => {
    await renderAt(`/tree/${CHECKOUT}`, withLedger({ tree: () => new Promise(() => {}) }))
    expect(await screen.findByText('Reading the ledger')).toBeInTheDocument()
    expect(screen.queryByRole('treegrid')).toBeNull()
  })

  it('draws the error state of the tree and tries again', async () => {
    const user = userEvent.setup()
    let fail = true
    const client = withLedger({ tree: () => (fail ? Promise.reject(new Error('down')) : Promise.resolve(TREE)) })
    await renderAt(`/tree/${CHECKOUT}`, client)
    expect(await screen.findByRole('alert')).toHaveTextContent('Ometsuke did not answer. Try again.')
    fail = false
    await user.click(screen.getByRole('button', { name: 'Try again' }))
    await shown()
  })

  it('keeps the tree when the entries cannot be read, and says so', async () => {
    await renderAt(SELECTED, withLedger({ entries: () => Promise.reject(new Error('down')) }))
    await waitFor(() => expect(grid()).toBeInTheDocument())
    expect(await screen.findByText('The marks of this container could not be read.')).toBeInTheDocument()
    expect(rows()).toHaveLength(9)
  })

  it('shows hostile text as text', async () => {
    const hostile = { ...TREE.roots[0]!.process, binary: '<img src=x onerror=alert(1)>', args: '<script>1</script>' }
    const client = withLedger({ tree: () => Promise.resolve({ roots: [{ process: hostile, children: [] }], truncated: false }) })
    await renderAt(`/tree/${CHECKOUT}`, client)
    await shown()
    expect(within(grid()).getByText('<img src=x onerror=alert(1)> <script>1</script>')).toBeInTheDocument()
    expect(document.querySelector('main img, main script')).toBeNull()
  })
})
