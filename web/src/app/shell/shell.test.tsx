import { cleanup, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt, withInstruments } from '@/test/render'

/** The top bar's block for a label: the link, or the div of the host. */
function block(label: string): HTMLElement {
  const element = within(screen.getByRole('banner')).getByText(label).parentElement
  if (element === null) throw new Error(`no block for ${label}`)
  return element
}

const nav = () => screen.getByRole('navigation', { name: 'Main' })

/** The label of a sidebar link: its first span, without the badge. */
const labelOf = (link: HTMLElement) => link.firstElementChild?.textContent

describe('the top bar', () => {
  it('reads the fixture instruments', async () => {
    await renderAt('/policies', createFixtureClient())
    expect(block('Host')).toHaveTextContent('lab-vm-01')
    expect(block('Tetragon')).toHaveTextContent('1.8.0 connected')
    expect(block('Events lost')).toHaveTextContent('0')
    expect(block('Enforcing')).toHaveTextContent('1 of 5 policies')
    expect(block('Judgment budget')).toHaveTextContent("12% of today's cap")
  })

  it('links to the logo, health twice, policies and settings', async () => {
    await renderAt('/policies', createFixtureClient())
    const links = within(screen.getByRole('banner')).getAllByRole('link')
    expect(links.map((a) => a.getAttribute('href'))).toEqual(['/', '/health', '/health', '/policies', '/settings'])
    expect(block('Host').tagName).toBe('DIV')
  })

  it('says "not available" for what has no source, keeping the links', async () => {
    await renderAt('/policies', withInstruments(createFixtureClient(), { host: 'lab-vm-01' }))
    expect(block('Host')).toHaveTextContent('lab-vm-01')
    for (const label of ['Tetragon', 'Events lost', 'Enforcing', 'Judgment budget']) {
      expect(block(label)).toHaveTextContent('not available')
      expect(block(label).tagName).toBe('A')
    }
  })

  it('takes the host from the newest entry, asking for it once', async () => {
    const client = withInstruments(createFixtureClient(), {})
    const entries = vi.spyOn(client.ledger, 'entries')
    await renderAt('/policies', client)
    expect(block('Host')).toHaveTextContent('lab-vm-01')
    expect(entries.mock.calls.filter(([q]) => q.limit === 1)).toHaveLength(1)
  })

  it('names the controls of a hostile host, from the newest entry and from the status alike', async () => {
    const hostile = 'lab\u202Evm\n<b>01'
    const fromEntry = withInstruments(createFixtureClient(), {})
    const newest = await fromEntry.ledger.entries({ limit: 1 })
    fromEntry.ledger.entries = () => Promise.resolve({ ...newest, entries: newest.entries.map((e) => ({ ...e, node: hostile })) })
    await renderAt('/policies', fromEntry)
    expect(block('Host')).toHaveTextContent('lab⟨U+202E⟩vm\\n<b>01')
    expect(block('Host').querySelector('b')).toBeNull()
    cleanup()
    await renderAt('/policies', withInstruments(createFixtureClient(), { host: hostile, enforcing: 'one\u200Bof five' }))
    expect(block('Host')).toHaveTextContent('lab⟨U+202E⟩vm\\n<b>01')
    expect(block('Enforcing')).toHaveTextContent('one⟨U+200B⟩of five')
  })

  it('says "not available" for the host too when there is none', async () => {
    const client = withInstruments(createFixtureClient(), {})
    client.ledger.entries = () => Promise.resolve({ entries: [], next: null })
    await renderAt('/policies', client)
    expect(block('Host')).toHaveTextContent('not available')
  })
})

describe('the sidebar', () => {
  it('lists the five groups and their pages in order', async () => {
    await renderAt('/policies', createFixtureClient())
    const groups = within(nav()).getAllByText(/^(Watch|Judge|Enforce|Record|System)$/)
    expect(groups.map((g) => g.textContent)).toEqual(['Watch', 'Judge', 'Enforce', 'Record', 'System'])
    const links = within(nav()).getAllByRole('link')
    expect(links.map(labelOf)).toEqual([
      'Overview',
      'Events',
      'Alert',
      'Process tree',
      'Kernel live',
      'Memory forensics',
      'Incident timeline',
      'Decisions',
      'Decision graphs',
      'Policies',
      'Kernel hardening',
      'Firewall',
      'Firewall live',
      'Audit log',
      'DFIR sweep',
      'Governance',
      'Health',
      'Nodes',
      'Settings',
      'Model usage',
    ])
    expect(links.map((a) => a.getAttribute('href'))).toEqual([
      '/',
      '/events',
      '/alerts',
      '/tree',
      '/kernel-live',
      '/memory',
      '/threats/timeline',
      '/decisions',
      '/graphs',
      '/policies',
      '/policies/hardening',
      '/protection/egress',
      '/protection/egress/live',
      '/audit',
      '/forensics',
      '/governance',
      '/health',
      '/nodes',
      '/settings',
      '/model-usage',
    ])
  })

  it('marks the page of a sub-route as current', async () => {
    await renderAt('/decisions/0142', createFixtureClient())
    const current = within(nav()).getAllByRole('link', { current: 'page' })
    expect(current.map(labelOf)).toEqual(['Decisions'])
  })

  it('marks Policies at the enforcement dialog', async () => {
    await renderAt('/policies/x/enforce', createFixtureClient())
    expect(within(nav()).getAllByRole('link', { current: 'page' }).map(labelOf)).toEqual(['Policies'])
  })

  it('shows the badge for waiting cases and no badge for none', async () => {
    await renderAt('/policies', createFixtureClient())
    const decisions = within(nav())
      .getAllByRole('link')
      .filter((a) => labelOf(a) === 'Decisions')[0]
    expect(within(decisions!).getByText('2')).toBeInTheDocument()
  })

  it.each([undefined, 0])('has no badge when waiting is %s', async (waiting) => {
    await renderAt('/policies', withInstruments(createFixtureClient(), { host: 'lab-vm-01', waiting }))
    const decisions = within(nav())
      .getAllByRole('link')
      .filter((a) => labelOf(a) === 'Decisions')[0]
    expect(decisions).toHaveTextContent(/^Decisions$/)
  })
})

describe('the skip link', () => {
  it('is the first stop of Tab', async () => {
    await renderAt('/policies', createFixtureClient())
    await userEvent.tab()
    expect(screen.getByRole('link', { name: 'Skip to the page' })).toHaveFocus()
    await userEvent.tab()
    expect(within(screen.getByRole('banner')).getAllByRole('link')[0]).toHaveFocus()
  })

  it('undoes every part of sr-only while it has the keyboard focus', async () => {
    await renderAt('/policies', createFixtureClient())
    const link = screen.getByRole('link', { name: 'Skip to the page' })
    const classes = link.className.split(' ')
    expect(classes).toContain('sr-only')
    // Tailwind's sr-only sets position, size, padding, margin, overflow, clip-path and white-space.
    for (const undo of ['size-auto', 'm-0', 'px-[12px]', 'overflow-visible', '[clip-path:none]']) {
      expect(classes).toContain(`focus-visible:${undo}`)
    }
  })

  it('moves focus to the page when used with Enter', async () => {
    await renderAt('/policies', createFixtureClient())
    await userEvent.tab()
    await userEvent.keyboard('{Enter}')
    expect(screen.getByRole('main')).toHaveFocus()
  })
})

describe('OIDC and RBAC identity in the operator menu', () => {
  it('shows the authenticated user, role and sign out link when OIDC auth is active', async () => {
    const client = createFixtureClient()
    client.auth.me = () =>
      Promise.resolve({
        subject: 'sub-1',
        name: 'Alice Admin',
        email: 'alice@example.test',
        role: 'admin',
        source: 'oidc',
      })
    await renderAt('/policies', client)
    const trigger = await screen.findByRole('button', { name: 'Alice Admin' })
    await userEvent.click(trigger)
    expect(screen.getByText('alice@example.test')).toBeInTheDocument()
    expect(screen.getByText('admin')).toBeInTheDocument()
    expect(screen.getByRole('menuitem', { name: 'Sign out' })).toHaveAttribute('href', '/auth/logout')
  })
})
