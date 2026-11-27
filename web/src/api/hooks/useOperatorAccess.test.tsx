import { act, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

it('checks a changed session once for all readers and ignores other storage keys', async () => {
  const client = createFixtureClient()
  const check = vi.spyOn(client, 'canOperate')
  await renderAt('/alerts', client)
  await userEvent.click(await screen.findByRole('button', { name: 'AI help' }))
  await screen.findByLabelText('Ask a question')
  check.mockClear()
  act(() => { window.dispatchEvent(new StorageEvent('storage', { key: 'ometsuke.theme' })) })
  expect(check).not.toHaveBeenCalled()
  for (const event of [
    new StorageEvent('storage', { key: 'ometsuke-token' }),
    new StorageEvent('storage', { key: null }),
    new Event('ometsuke-session-ready'),
  ]) {
    await act(async () => {
      window.dispatchEvent(event)
      await Promise.resolve()
    })
    expect(check).toHaveBeenCalledTimes(1)
    check.mockClear()
  }
})
