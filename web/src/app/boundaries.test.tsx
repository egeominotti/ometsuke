import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { CaseView } from '@/api/pending/desk'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'
import { RootBoundary } from './boundaries'

const PAGE_FAILED = 'This page failed to draw. The rest of the console still works.'

afterEach(() => {
  vi.restoreAllMocks()
})

/** React reports a caught render error on the console; the tests expect it and keep the output clean. */
function quietErrors() {
  return vi.spyOn(console, 'error').mockImplementation(() => undefined)
}

describe('a page that fails to draw', () => {
  it('says so inside the shell, which keeps working, and draws the page again on "Try again"', async () => {
    quietErrors()
    const client = createFixtureClient()
    // A malformed answer: the page cannot draw a case that is not an object.
    const read = vi.spyOn(client.desk, 'case').mockResolvedValueOnce(null as unknown as CaseView)
    await renderAt('/decisions/0142', client)
    expect(await screen.findByText(PAGE_FAILED)).toHaveAttribute('role', 'alert')
    expect(screen.getByRole('banner')).toBeInTheDocument()
    expect(screen.getByRole('navigation', { name: 'Main' })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByRole('heading', { level: 1, name: 'Case 0142' })).toBeInTheDocument()
    expect(screen.queryByText(PAGE_FAILED)).toBeNull()
    expect(read).toHaveBeenCalledTimes(2)
  })

  it('is left behind when the reader goes to another page', async () => {
    quietErrors()
    const client = createFixtureClient()
    vi.spyOn(client.desk, 'case').mockResolvedValue(null as unknown as CaseView)
    const rendered = await renderAt('/decisions/0142', client)
    await screen.findByText(PAGE_FAILED)
    const nav = screen.getByRole('navigation', { name: 'Main' })
    const decisions = within(nav).getAllByRole('link').find((a) => a.getAttribute('href') === '/decisions')
    await userEvent.click(decisions as HTMLElement)
    await waitFor(() => expect(rendered.location().pathname).toBe('/decisions'))
    expect(await screen.findByRole('heading', { level: 1, name: 'Decisions' })).toBeInTheDocument()
    expect(screen.queryByText(PAGE_FAILED)).toBeNull()
  })
})

describe('the console failing to draw', () => {
  it('says so and offers to reload the page', async () => {
    quietErrors()
    const reload = vi.fn()
    vi.stubGlobal('location', { ...window.location, reload })
    function Broken(): never {
      throw new Error('broken')
    }
    render(
      <RootBoundary>
        <Broken />
      </RootBoundary>,
    )
    expect(screen.getByRole('alert')).toHaveTextContent('The console failed to draw.')
    await userEvent.click(screen.getByRole('button', { name: 'Reload the console' }))
    expect(reload).toHaveBeenCalledOnce()
    vi.unstubAllGlobals()
  })
})
