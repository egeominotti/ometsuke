import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ConsoleClient } from '@/api/client'
import type { components } from '@/api/generated/schema'
import type { DeskApi } from '@/api/pending/desk'
import { makeEntry, NOT_CONNECTED } from '@/api/testkit'
import { createUnavailable } from '@/api/unavailable'
import { createFixtureClient } from '@/fixtures/client'
import { FIRST_ENTRY } from '@/fixtures/ledger-events'
import { renderAt } from '@/test/render'

type S = components['schemas']

const aside = () => screen.getByRole('complementary', { name: 'Selected entry' })

/** Waits until the aside shows an entry and has read what the desk says of it. */
async function shown(): Promise<HTMLElement> {
  await waitFor(() => expect(within(aside()).getByRole('heading', { level: 2 })).toBeInTheDocument())
  await waitFor(() => expect(aside()).not.toHaveAttribute('aria-busy', 'true'))
  return aside()
}

/** A client that knows one entry, given as its row and its detail. */
function withOne(entry: S['Entry'], lineage: S['Process'][] = []): ConsoleClient {
  const base = createFixtureClient()
  const detail: S['EntryDetail'] = {
    entry,
    process: entry.process,
    container: { id: entry.process.container_id, name: '', image: '' },
    lineage,
  }
  return {
    ...base,
    ledger: {
      ...base.ledger,
      entries: () => Promise.resolve({ entries: [entry], next: null }),
      entry: () => Promise.resolve(detail),
    },
  }
}

beforeEach(() => {
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(695)
  vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(700)
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('the selected entry', () => {
  it('shows the fixture entry with its context', async () => {
    await renderAt(`/events?entry=${FIRST_ENTRY}`, createFixtureClient())
    const box = within(await shown())
    expect(box.getByText('14:02:11.482Z, kprobe on tcp_connect')).toBeInTheDocument()
    expect(box.getByRole('heading', { level: 2, name: 'An outbound connection from a binary in /tmp' })).toBeInTheDocument()
    expect(box.getByText('…NTI3MTQ=')).toBeInTheDocument()
    expect(box.getByText('/bin/sh, pid 52707')).toBeInTheDocument()
    expect(box.getByText('uid 1000')).toBeInTheDocument()
    expect(box.getByText('9c41d07be2a1').parentElement).toHaveTextContent('checkout-api 9c41d07be2a1')
    expect(box.getByText('registry.example/checkout-api:2.4.1')).toBeInTheDocument()
    expect(box.getByText("Descends from the container's first process")).toBeInTheDocument()
    expect(box.getByText('Destination').nextElementSibling).toHaveTextContent('203.0.113.7:4444, tcp')
    expect(box.getByRole('link', { name: 'tmp-binary-connect' })).toHaveAttribute('href', '/policies/tmp-binary-connect')
    expect(box.getByText('Killed the process')).toBeInTheDocument()
    expect(box.getByText('In plain words, from the language model')).toBeInTheDocument()
    expect(box.getByRole('link', { name: 'Ask the model about it' })).toHaveAttribute('href', '/decisions/0142')
    expect(box.getByText('How far to trust this entry')).toBeInTheDocument()
    expect(box.getByRole('link', { name: 'Read the case' })).toHaveAttribute('href', '/decisions/0142')
    const lineage = box.getByRole('link', { name: 'See its lineage' }).getAttribute('href') ?? ''
    expect(lineage).toBe(
      `/tree/9c41d07be2a1f3c5d8e0b7a6c4f2e1d?process=${encodeURIComponent('bGFiLXZtLTAxOjk3MTg2MjUwMDAwMDA6NTI3MTQ=')}`,
    )
  })

  it('uses the headline and leaves out what the desk would say while it is unavailable', async () => {
    const client = { ...createFixtureClient(), desk: createUnavailable<DeskApi>('decisions', NOT_CONNECTED) }
    await renderAt(`/events?entry=${FIRST_ENTRY}`, client)
    const box = within(await shown())
    expect(box.getByRole('heading', { level: 2, name: 'A kprobe event on tcp_connect' })).toBeInTheDocument()
    expect(box.queryByText('In plain words, from the language model')).toBeNull()
    expect(box.queryByRole('link', { name: 'Read the case' })).toBeNull()
    expect(box.getByText('How far to trust this entry')).toBeInTheDocument()
  })

  it('shows hostile text as text', async () => {
    const hostile = '"><img src=x onerror=alert(1)>\nsecond line'
    const entry = makeEntry('h', { process: { ...makeEntry('h').process, binary: '/bin/x', args: hostile } })
    await renderAt('/events?entry=h', withOne(entry))
    const box = within(await shown())
    const row = within(screen.getByRole('grid', { name: 'Event ledger' })).getAllByRole('row')[1]!
    expect(row).toHaveTextContent('/bin/x "><img src=x onerror=alert(1)>\\nsecond line')
    expect(box.getByText(/onerror=alert\(1\)>/)).toHaveTextContent('/bin/x "><img src=x onerror=alert(1)>\\nsecond line')
    expect(document.querySelector('img[src="x"], [onerror]')).toBeNull()
  })

  it('says what was missing from the entry', async () => {
    const entry = makeEntry('g', { gaps: ['truncated', 'parent-missing'] })
    await renderAt('/events?entry=g', withOne(entry))
    const box = within(await shown())
    expect(box.getByText('Arguments were truncated; Parent not found in the process cache')).toBeInTheDocument()
    expect(box.getByText('unknown')).toBeInTheDocument()
  })

  it('leaves out the container rows and the lineage link for a process outside a container', async () => {
    await renderAt('/events?entry=a', withOne(makeEntry('a')))
    const box = within(await shown())
    expect(box.getByRole('heading', { level: 2, name: 'A program started' })).toBeInTheDocument()
    expect(box.getByText('host')).toBeInTheDocument()
    expect(box.queryByText('Lineage')).toBeNull()
    expect(box.queryByText('Image')).toBeNull()
    expect(box.queryByText('Policy')).toBeNull()
    expect(box.queryByText('What the kernel did')).toBeNull()
    expect(box.queryByRole('link', { name: 'See its lineage' })).toBeNull()
  })

  it('shows the exit status and the working directory of a process that has them', async () => {
    const process = { ...makeEntry('x').process, cwd: '/home/ometsuke', exited: '2026-11-25T12:23:09.32Z', exit_status: 127 }
    await renderAt('/events?entry=x', withOne(makeEntry('x', { kind: 'exit', exit_status: 127, process })))
    const box = within(await shown())
    expect(box.getByText('Exit status', { selector: 'dt' }).nextElementSibling).toHaveTextContent(/^127$/)
    expect(box.getByText('Working directory', { selector: 'dt' }).nextElementSibling).toHaveTextContent(/^\/home\/ometsuke$/)
  })

  it('leaves both rows out without a value, and the code of a process a signal ended', async () => {
    const killed = { ...makeEntry('s').process, exited: '2026-11-25T14:02:11.483Z', exit_signal: 'SIGKILL', exit_status: 0 }
    await renderAt('/events?entry=s', withOne(makeEntry('s', { process: killed })))
    const box = within(await shown())
    expect(box.queryByText('Exit status')).toBeNull()
    expect(box.queryByText('Working directory')).toBeNull()
  })

  it('says a process started by docker exec does not descend from the first process', async () => {
    const process = { ...makeEntry('e').process, container_id: 'c1', in_init_tree: false }
    await renderAt('/events?entry=e', withOne(makeEntry('e', { process })))
    const box = within(await shown())
    expect(box.getByText('Lineage', { selector: 'dt' }).nextElementSibling).toHaveTextContent(
      "Does not descend from the container's first process",
    )
  })

  it('offers to try again when the entry cannot be read', async () => {
    const base = createFixtureClient()
    const client = { ...base, ledger: { ...base.ledger, entry: () => Promise.reject(new Error('down')) } }
    await renderAt(`/events?entry=${FIRST_ENTRY}`, client)
    expect(await within(aside()).findByRole('button', { name: 'Try again' }, { timeout: 2000 })).toBeInTheDocument()
  })

  it('names control characters in the well and the rows, and copies the command as it came', async () => {
    const writeText = vi.fn(() => Promise.resolve())
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true })
    const args = 'harmless \u202Efdp.exe -- and more'
    const entry = makeEntry('r', {
      process: { ...makeEntry('r').process, binary: '/tmp/\u202Ex', args, container_id: 'c1' },
      args: ['to\u202Eol'],
      hook: 'tcp_connect',
      policy: 'p\u202Eq',
    })
    const parent = { ...entry.process, binary: '/bin/\u202Esh', pid: 7 }
    await renderAt('/events?entry=r', withOne(entry, [parent]))
    const box = within(await shown())
    expect(box.getByText('/tmp/⟨U+202E⟩x harmless ⟨U+202E⟩fdp.exe -- and more')).toBeInTheDocument()
    expect(box.getByText('/bin/⟨U+202E⟩sh, pid 7')).toBeInTheDocument()
    expect(box.getByText('to⟨U+202E⟩ol')).toBeInTheDocument()
    expect(box.getByRole('link', { name: 'p⟨U+202E⟩q' })).toHaveAttribute('href', `/policies/${encodeURIComponent('p\u202Eq')}`)
    expect(aside().textContent).not.toContain('\u202E')
    await userEvent.click(box.getByRole('button', { name: 'Copy the command line' }))
    expect(writeText).toHaveBeenCalledWith(`/tmp/\u202Ex ${args}`)
    Object.defineProperty(navigator, 'clipboard', { value: undefined, configurable: true })
  })
  it('names control characters in the title, the head and the IDs', async () => {
    const process = { ...makeEntry('k').process, exec_id: 'aaaaaaaaaa\u202Ebcdefgh', container_id: 'c\u202E1' }
    const entry = makeEntry('k', { kind: 'kprobe', hook: 'tcp\u202E_connect', process })
    await renderAt('/events?entry=k', withOne(entry))
    const box = within(await shown())
    expect(box.getByRole('heading', { level: 2, name: 'A kprobe event on tcp⟨U+202E⟩_connect' })).toBeInTheDocument()
    expect(box.getByText('14:02:11.480Z, kprobe on tcp⟨U+202E⟩_connect')).toBeInTheDocument()
    expect(box.getByText('…⟨U+202E⟩bcdefgh')).toBeInTheDocument()
    expect(box.getByText('c⟨U+202E⟩1')).toBeInTheDocument()
    expect(aside().textContent).not.toContain('\u202E')
  })

  it('names control characters in what the desk says', async () => {
    const entry = makeEntry('d')
    const client = {
      ...withOne(entry),
      desk: {
        ...createFixtureClient().desk,
        forEntry: () =>
          Promise.resolve({ title: 'An odd \u202Etitle', explanation: ['plain \u202Etext ', { strong: 'b\u200Bold' }], caseTo: '/decisions/1' }),
      },
    }
    await renderAt('/events?entry=d', client)
    const box = within(await shown())
    expect(box.getByRole('heading', { level: 2, name: 'An odd ⟨U+202E⟩title' })).toBeInTheDocument()
    expect(box.getByText('b⟨U+200B⟩old')).toBeInTheDocument()
    expect(aside().textContent).not.toMatch(/[\u202E\u200B]/)
  })
})

