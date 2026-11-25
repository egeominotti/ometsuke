import { act, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { CHECKOUT, CONTAINERS } from '@/fixtures/ledger-events'
import { driven } from '@/test/liveClient'
import { renderAt } from '@/test/render'
import { SELECTED, shown } from '@/test/treeHarness'

afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
})

describe('the process tree on a live ledger', () => {
  it('reads the tree, its entries and the containers again, at most once a second, when entries of its container arrive', async () => {
    const { client, send, reads } = driven()
    await renderAt(SELECTED, client)
    await shown()
    const before = reads()
    vi.useFakeTimers({ shouldAdvanceTime: true })
    send(CHECKOUT, 'live-1')
    send(CHECKOUT, 'live-2')
    send(CHECKOUT, 'live-3')
    expect(reads()).toEqual(before)
    await act(() => vi.advanceTimersByTimeAsync(1000))
    await waitFor(() => expect(reads()).toEqual({ tree: before.tree + 1, entries: before.entries + 1, containers: before.containers + 1 }))
  })

  it('keeps the tree as it is for entries of another container, but learns a container it has not listed', async () => {
    const { client, send, reads } = driven()
    await renderAt(SELECTED, client)
    await shown()
    const before = reads()
    vi.useFakeTimers({ shouldAdvanceTime: true })
    send(CONTAINERS[1]?.id ?? '', 'other')
    send('', 'host')
    await act(() => vi.advanceTimersByTimeAsync(1500))
    expect(reads()).toEqual(before)
    send('0123456789abcdef0123456789abcde', 'new')
    await act(() => vi.advanceTimersByTimeAsync(1000))
    await waitFor(() => expect(reads()).toEqual({ ...before, containers: before.containers + 1 }))
  })

  it('matches the container by the short ID of the address too', async () => {
    const { client, send, reads } = driven()
    // The fixtures know the container by its whole ID only: the tree answers 404, and is asked again all the same.
    await renderAt('/tree/9c41d07be2a1', client)
    await screen.findByRole('alert')
    const before = reads()
    vi.useFakeTimers({ shouldAdvanceTime: true })
    send(CHECKOUT, 'live-1')
    await act(() => vi.advanceTimersByTimeAsync(1000))
    await waitFor(() => expect(reads().tree).toBe(before.tree + 1))
  })

  it('follows one stream, and closes it when the page is left', async () => {
    const { client, streams } = driven()
    const rendered = await renderAt(SELECTED, client)
    await shown()
    expect(streams).toHaveLength(1)
    const nav = within(screen.getByRole('navigation', { name: 'Main' }))
    await userEvent.click(nav.getAllByRole('link').find((a) => a.getAttribute('href') === '/decisions') as HTMLElement)
    await waitFor(() => expect(rendered.location().pathname).toBe('/decisions'))
    expect(streams).toHaveLength(0)
  })
})
