import { act, screen, waitFor, within } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import { driven } from '@/test/liveClient'
import { renderAt } from '@/test/render'

afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
})

it('refreshes the real-time watch once for a burst and renders the new count before its next clock poll', async () => {
  const { client, send } = driven()
  let total = 1
  const original = client.ledger.density.bind(client.ledger)
  const read = vi.spyOn(client.ledger, 'density').mockImplementation(async (...args) => ({ ...(await original(...args)), total }))
  await renderAt('/?watch=live', client)
  const watch = within(screen.getByRole('region', { name: 'The watch' }))
  await waitFor(() => expect(watch.getByText(/^In the/)).toHaveTextContent('reported 1 event'))
  expect(read.mock.calls[0]?.slice(1)).toEqual([60, true])
  const before = read.mock.calls.length
  vi.useFakeTimers({ shouldAdvanceTime: true })
  total = 4
  send('', 'first')
  send('', 'second')
  send('', 'third')
  expect(read).toHaveBeenCalledTimes(before)
  await act(() => vi.advanceTimersByTimeAsync(1000))
  await waitFor(() => expect(watch.getByText(/^In the/)).toHaveTextContent('reported 4 events'))
  expect(read).toHaveBeenCalledTimes(before + 1)
})

it.each([60, 300])('keeps the %i-second recording window out of live invalidations', async (seconds) => {
  const { client, send } = driven()
  const read = vi.spyOn(client.ledger, 'density')
  await renderAt('/?window_seconds=' + String(seconds), client)
  await waitFor(() => expect(read).toHaveBeenCalled())
  expect(read.mock.calls[0]?.slice(1)).toEqual([seconds, false])
  const before = read.mock.calls.length
  vi.useFakeTimers({ shouldAdvanceTime: true })
  send('', 'live')
  await act(() => vi.advanceTimersByTimeAsync(1200))
  expect(read).toHaveBeenCalledTimes(before)
})

it('reads the host clock again when the stream stays quiet', async () => {
  vi.useFakeTimers({ shouldAdvanceTime: true })
  const { client } = driven()
  const read = vi.spyOn(client.ledger, 'density')
  await renderAt('/?watch=live', client)
  const before = read.mock.calls.length
  expect(before).toBeGreaterThan(0)
  await act(() => vi.advanceTimersByTimeAsync(2000))
  await waitFor(() => expect(read.mock.calls.length).toBeGreaterThan(before))
  expect(read.mock.lastCall?.slice(1)).toEqual([60, true])
})
