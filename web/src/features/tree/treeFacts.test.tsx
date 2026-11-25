import { screen, within } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import type { components } from '@/api/generated/schema'
import { CHECKOUT } from '@/fixtures/ledger-events'
import { TREE } from '@/fixtures/ledger-tree'
import { renderAt } from '@/test/render'
import { aside, shown, withLedger } from '@/test/treeHarness'

type S = components['schemas']

const base = TREE.roots[0]!.process
const INIT: S['Process'] = { ...base, exec_id: 'init', pid: 1, in_init_tree: true }
// What `docker exec` starts: a root of its own, outside the first process's lineage.
const EXEC: S['Process'] = { ...base, exec_id: 'exec', parent_exec_id: '', pid: 21466, binary: '/bin/sh', args: '-c id', in_init_tree: false }
const CHILD: S['Process'] = {
  ...base,
  exec_id: 'child',
  parent_exec_id: 'exec',
  pid: 21476,
  binary: '/usr/bin/id',
  args: '',
  in_init_tree: false,
  cwd: '/home/ometsuke',
  started: '2026-11-25T12:23:09.235Z',
  exited: '2026-11-25T12:23:09.320Z',
  exit_status: 127,
}
const FOREST: S['ProcessTree'] = {
  roots: [
    { process: INIT, children: [] },
    { process: EXEC, children: [{ process: CHILD, children: [] }] },
  ],
  truncated: false,
}
const client = () =>
  withLedger({
    tree: () => Promise.resolve(FOREST),
    entries: () => Promise.resolve({ entries: [], next: null }),
    containers: () => Promise.resolve([{ id: CHECKOUT, name: 'checkout-api', image: '' }]),
  })

const value = (label: string) => within(aside()).getByText(label, { selector: 'dt' }).nextElementSibling

describe('the selected process, by what the API says of it', () => {
  it('counts the depth only inside the first process’s lineage', async () => {
    await renderAt(`/tree/${CHECKOUT}?process=init`, client())
    await shown()
    expect(value('Depth')).toHaveTextContent("The container's first process")
  })

  it('does not place a process started by docker exec below the first process', async () => {
    await renderAt(`/tree/${CHECKOUT}?process=exec`, client())
    await shown()
    expect(value('Depth')).toHaveTextContent("Does not descend from the container's first process")
  })

  it('shows the exit status and the working directory when the API has them', async () => {
    await renderAt(`/tree/${CHECKOUT}?process=child`, client())
    await shown()
    expect(value('Exit status')).toHaveTextContent(/^127$/)
    expect(value('Working directory')).toHaveTextContent(/^\/home\/ometsuke$/)
    expect(value('Depth')).toHaveTextContent("Does not descend from the container's first process")
  })

  it('leaves both rows out when it does not', async () => {
    await renderAt(`/tree/${CHECKOUT}?process=init`, client())
    await shown()
    const box = within(aside())
    expect(box.queryByText('Exit status')).toBeNull()
    expect(box.queryByText('Working directory')).toBeNull()
  })

  it('leaves the code out for a process a signal ended, whose signal the Ended row shows', async () => {
    const killed = { ...CHILD, exit_status: 0, exit_signal: 'SIGKILL' }
    const signalled = withLedger({
      tree: () => Promise.resolve({ roots: [{ process: killed, children: [] }], truncated: false }),
      entries: () => Promise.resolve({ entries: [], next: null }),
    })
    await renderAt(`/tree/${CHECKOUT}?process=child`, signalled)
    await shown()
    expect(within(aside()).queryByText('Exit status')).toBeNull()
    expect(value('Ended')).toHaveTextContent('12:23:09.320Z, SIGKILL')
  })

  it('shows a working directory as text, its controls named', async () => {
    const hostile = { ...CHILD, cwd: '/tmp/‮evil\n<b>x</b>' }
    const odd = withLedger({
      tree: () => Promise.resolve({ roots: [{ process: hostile, children: [] }], truncated: false }),
      entries: () => Promise.resolve({ entries: [], next: null }),
    })
    await renderAt(`/tree/${CHECKOUT}?process=child`, odd)
    await shown()
    expect(value('Working directory')!.textContent).toBe('/tmp/⟨U+202E⟩evil\\n<b>x</b>')
    expect(aside().querySelector('b')).toBeNull()
  })
})

describe('the container the address names', () => {
  it.each([
    ['its short ID', CHECKOUT.slice(0, 12)],
    ['the ID Tetragon reports', CHECKOUT],
    ['its full ID', `${CHECKOUT}${'0'.repeat(64 - CHECKOUT.length)}`],
  ])('is named and listed once when the address holds %s', async (_, id) => {
    await renderAt(`/tree/${id}`, client())
    await shown()
    const select = screen.getByRole('combobox', { name: 'Container' })
    expect(within(select).getAllByRole('option').map((o) => o.textContent)).toEqual(['checkout-api, 9c41d07be2a1'])
    expect(select).toHaveValue(CHECKOUT)
    expect(screen.getByText(/^Everything that ran in/, { selector: 'p' })).toHaveTextContent(/^Everything that ran in checkout-api/)
  })

  it('is added by its short ID when the list does not know it', async () => {
    await renderAt('/tree/aaaaaaaaaaaa', client())
    await shown()
    const select = screen.getByRole('combobox', { name: 'Container' })
    expect(within(select).getAllByRole('option').map((o) => o.textContent)).toEqual(['checkout-api, 9c41d07be2a1', 'aaaaaaaaaaaa'])
    expect(select).toHaveValue('aaaaaaaaaaaa')
  })
})
