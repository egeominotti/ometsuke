import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { CaseView } from '@/api/pending/desk'
import { createFixtureClient } from '@/fixtures/client'
import { CASE_0142 } from '@/fixtures/desk-cases'
import { renderAt } from '@/test/render'

const SEALED = {
  verdict: 'rejected',
  by: 'Night shift',
  at: '2026-11-24T22:18:04Z',
  reason: 'Known job. Drafted a policy instead.',
} as const

/** Opens case 0142 as the desk answers it with `change` applied, and waits until it is drawn. */
async function openCase(change: Partial<CaseView>) {
  const client = createFixtureClient()
  vi.spyOn(client.desk, 'case').mockResolvedValue({ ...CASE_0142, ...change })
  const seal = vi.spyOn(client.desk, 'seal')
  await renderAt('/decisions/0142', client)
  await screen.findByRole('heading', { level: 2, name: 'A downloaded binary was executed and called out' })
  return seal
}

describe('a case that cannot be sealed', () => {
  it('offers no seal once the case is sealed, and shows the seal it has: verdict, who, when and why', async () => {
    const seal = await openCase({ status: 'sealed', canSeal: false, sealed: SEALED })
    expect(screen.queryByRole('region', { name: 'Your decision' })).toBeNull()
    for (const name of ['Approve', 'Reject']) expect(screen.queryByRole('button', { name })).toBeNull()
    expect(screen.queryByRole('textbox', { name: 'Reason, kept in the audit log' })).toBeNull()
    const panel = screen.getByRole('region', { name: 'The seal' })
    expect(within(panel).getByRole('img', { name: 'Rejected' })).toBeInTheDocument()
    expect(within(panel).getByText('Rejected by Night shift, 24 Nov 22:18Z')).toBeInTheDocument()
    expect(within(panel).getByText(SEALED.reason)).toBeInTheDocument()
    // Nothing on the page can reach the desk's seal.
    for (const button of screen.queryAllByRole('button')) await userEvent.click(button)
    expect(seal).not.toHaveBeenCalled()
  })

  it('says "Sealed" when the desk sends no record of the seal', async () => {
    await openCase({ status: 'sealed', canSeal: false, sealed: undefined })
    const panel = screen.getByRole('region', { name: 'The seal' })
    expect(within(panel).getByText('Sealed')).toBeInTheDocument()
    expect(within(panel).queryByRole('img')).toBeNull()
    expect(screen.queryByRole('button', { name: 'Reject' })).toBeNull()
  })

  it('follows the desk, not the status word: a waiting case the desk will not let be sealed offers no seal', async () => {
    await openCase({ status: 'waiting', canSeal: false })
    expect(screen.queryByRole('button', { name: 'Approve' })).toBeNull()
    expect(within(screen.getByRole('region', { name: 'The seal' })).getByText('This case cannot be sealed now.')).toBeInTheDocument()
  })

  it('prints a verdict this interface does not know as it came, without a seal it cannot draw', async () => {
    await openCase({ status: 'sealed', canSeal: false, sealed: { ...SEALED, verdict: 'constructor' as 'approved' } })
    const panel = screen.getByRole('region', { name: 'The seal' })
    expect(within(panel).getByText('constructor by Night shift, 24 Nov 22:18Z')).toBeInTheDocument()
    expect(within(panel).queryByRole('img')).toBeNull()
  })

  it('shows hostile words of the record as text', async () => {
    await openCase({ status: 'sealed', canSeal: false, sealed: { ...SEALED, by: 'Eve\u202E<b>x', reason: 'a\u0000b' } })
    const panel = screen.getByRole('region', { name: 'The seal' })
    expect(panel.querySelector('b')).toBeNull()
    expect(panel.textContent).not.toContain('\u202E')
    expect(panel.textContent).not.toContain('\u0000')
  })

  it('builds isolate-container link for hex containers and keeps Look at the lineage visible when sealed', async () => {
    await openCase({ status: 'sealed', canSeal: false, sealed: { ...SEALED, verdict: 'approved' } })
    const panel = screen.getByRole('region', { name: 'The seal' })
    const execLink = within(panel).getByRole('link', { name: 'Execute response action' })
    expect(execLink.getAttribute('href')).toContain('kind=isolate-container')
    expect(execLink.getAttribute('href')).toContain('container=9c41d07be2a1f3c5d8e0b7a6c4f2e1d')
    expect(within(panel).getByRole('link', { name: 'Look at the lineage' })).toHaveAttribute('href', CASE_0142.seal.lineageTo)
  })

  it('falls back to freeze-process when lineage does not carry a hex container ID', async () => {
    await openCase({
      status: 'sealed',
      canSeal: false,
      sealed: { ...SEALED, verdict: 'approved' },
      seal: { ...CASE_0142.seal, lineageTo: '/tree/host-process?pid=52699' },
    })
    const panel = screen.getByRole('region', { name: 'The seal' })
    const execLink = within(panel).getByRole('link', { name: 'Execute response action' })
    expect(execLink.getAttribute('href')).toContain('kind=freeze-process')
    expect(execLink.getAttribute('href')).toContain('pid=52699')
    expect(execLink.getAttribute('href')).not.toContain('container=')
  })

  it('shows a read-only RBAC notice for an OIDC viewer on an open case', async () => {
    const client = createFixtureClient()
    client.auth = { me: () => Promise.resolve({ subject: 'u1', name: 'Viewer', email: 'v@example.test', role: 'viewer', source: 'oidc' }) }
    const seal = vi.spyOn(client.desk, 'seal')
    await renderAt('/decisions/0142', client)
    expect(await screen.findByText(/requires the operator or admin role/i)).toBeVisible()
    await userEvent.click(screen.getByRole('button', { name: 'Approve' }))
    expect(seal).not.toHaveBeenCalled()
  })
})
