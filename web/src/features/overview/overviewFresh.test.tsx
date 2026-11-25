import { act, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { CHECKOUT } from '@/fixtures/ledger-events'
import { renderAt } from '@/test/render'
import { driven } from '@/test/liveClient'

afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
})

describe('the overview on a live ledger', () => {
  it('reads the containers again, at most once a second, when an entry of a container it does not list arrives', async () => {
    const { client, send, reads } = driven()
    await renderAt('/', client)
    await screen.findByRole('table', { name: 'Latest entries' })
    const before = reads()
    vi.useFakeTimers({ shouldAdvanceTime: true })
    send(CHECKOUT, 'known')
    await act(() => vi.advanceTimersByTimeAsync(1500))
    expect(reads().containers).toBe(before.containers)
    send('0123456789abcdef0123456789abcde', 'new-1')
    send('fedcba9876543210fedcba987654321', 'new-2')
    await act(() => vi.advanceTimersByTimeAsync(1000))
    await waitFor(() => expect(reads().containers).toBe(before.containers + 1))
  })
})
