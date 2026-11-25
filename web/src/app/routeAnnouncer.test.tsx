import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { createFixtureClient } from '@/fixtures/client'
import { CONTAINERS } from '@/fixtures/ledger-events'
import { renderAt } from '@/test/render'

const announcer = () => document.getElementById('route-announcer') as HTMLElement
const sidebarLink = (href: string) =>
  within(screen.getByRole('navigation', { name: 'Main' }))
    .getAllByRole('link')
    .find((a) => a.getAttribute('href') === href) as HTMLElement

describe('a change of page', () => {
  it('says nothing and moves nothing on the first load', async () => {
    await renderAt('/decisions', createFixtureClient())
    await screen.findByRole('heading', { level: 1, name: 'Decisions' })
    expect(announcer()).toHaveAttribute('aria-live', 'polite')
    expect(announcer()).toHaveTextContent(/^$/)
    expect(document.getElementById('page')).not.toHaveFocus()
  })

  it('moves the focus to the page and says its title politely', async () => {
    const rendered = await renderAt('/decisions', createFixtureClient())
    await userEvent.click(sidebarLink('/audit'))
    await waitFor(() => expect(rendered.location().pathname).toBe('/audit'))
    await waitFor(() => expect(document.getElementById('page')).toHaveFocus())
    expect(announcer()).toHaveTextContent(/^Audit log$/)
  })

  it('leaves the focus on a control of the page that changed the address itself', async () => {
    const rendered = await renderAt(`/tree/${CONTAINERS[0]?.id ?? ''}`, createFixtureClient())
    const chooser = await screen.findByRole('combobox', { name: 'Container' })
    await userEvent.selectOptions(chooser, CONTAINERS[1]?.id ?? '')
    await waitFor(() => expect(rendered.location().pathname).toBe(`/tree/${CONTAINERS[1]?.id ?? ''}`))
    expect(screen.getByRole('combobox', { name: 'Container' })).toHaveFocus()
    expect(announcer()).toHaveTextContent(/^Process tree$/)
  })
})
