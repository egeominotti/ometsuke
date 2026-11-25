import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createFixtureClient } from '@/fixtures/client'
import { CHECKOUT, CONTAINERS } from '@/fixtures/ledger-events'
import { param, renderAt } from '@/test/render'

beforeEach(() => {
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(695)
  vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(700)
})

afterEach(() => {
  vi.restoreAllMocks()
})

const filter = () => screen.getByRole('group', { name: 'Container' })

describe('the container filter', () => {
  it('shows the container the address filters on, by name and short ID, and the footer names it', async () => {
    await renderAt(`/events?container=${CHECKOUT}`, createFixtureClient())
    expect(await within(filter()).findByText('checkout-api')).toBeInTheDocument()
    expect(within(filter()).getByText('9c41d07be2a1')).toHaveClass('font-mono')
    expect(within(filter()).getByText('Container')).toHaveClass('text-label')
    expect(await screen.findByText(/^\d+ entries of container checkout-api, of 6,180 entries in the last 15 minutes\.$/)).toBeInTheDocument()
  })

  it('clears it: the address loses it, the API is asked without it and the bar is as the mockup draws it', async () => {
    const client = createFixtureClient()
    const entries = vi.spyOn(client.ledger, 'entries')
    const app = await renderAt(`/events?container=${CHECKOUT}&kind=exec`, client)
    await within(filter()).findByText('checkout-api')
    await userEvent.click(within(filter()).getByRole('button', { name: 'Clear' }))
    expect(param(app, 'container')).toBeNull()
    expect(param(app, 'kind')).toBe('exec')
    expect(screen.queryByRole('group', { name: 'Container' })).toBeNull()
    await waitFor(() => expect(entries).toHaveBeenLastCalledWith(expect.not.objectContaining({ container: CHECKOUT }), expect.anything()))
    expect(await screen.findByText(/^\d+ of 6,180 entries in the last 15 minutes\.$/)).toBeInTheDocument()
  })

  it('is not drawn without a container in the address', async () => {
    await renderAt('/events', createFixtureClient())
    await screen.findByText(/of 6,180 entries/)
    expect(screen.queryByRole('group', { name: 'Container' })).toBeNull()
  })

  it('names a container the API does not list by what the address holds, made printable', async () => {
    await renderAt(`/events?container=${encodeURIComponent('dead\u202Ebeef')}`, createFixtureClient())
    expect(await within(filter()).findByText('dead⟨U+202E⟩beef')).toHaveClass('font-mono')
  })

  it('shows a hostile container name as text', async () => {
    const client = createFixtureClient()
    vi.spyOn(client.ledger, 'containers').mockResolvedValue(CONTAINERS.map((c) => (c.id === CHECKOUT ? { ...c, name: 'shop\u202E<b>x' } : c)))
    await renderAt(`/events?container=${CHECKOUT}`, client)
    expect(await within(filter()).findByText('shop⟨U+202E⟩<b>x')).toBeInTheDocument()
    expect(filter().querySelector('b')).toBeNull()
  })
})
