import { cleanup, fireEvent, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'
import { ProblemError } from '@/api/client'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

const path = '/protection/egress?target=systemd%3Abackup.service'
const select = (name: string, value: string) => userEvent.selectOptions(screen.getByLabelText(name), value)
const type = (name: string, value: string) => fireEvent.change(screen.getByLabelText(name), { target: { value } })

it('opens workload discovery from Protection and traces a destination to its recorded verdict', async () => {
  await renderAt('/protection', createFixtureClient())
  await userEvent.click(await screen.findByRole('link', { name: 'Workload egress' }))
  await screen.findByLabelText('Workload')
  await select('Workload', 'systemd:backup.service')
  const evidence = await screen.findByText('198.51.100.24 · TCP 443')
  await userEvent.click(evidence)
  expect(await screen.findAllByText('Would deny')).toHaveLength(2)
  expect(screen.getByText('2 outside policy')).toBeVisible()
})

it('separately seals the trial and confirmation, binding each request to the reviewed generation', async () => {
  const client = createFixtureClient()
  const change = vi.spyOn(client.egress, 'update')
  await renderAt(path, client)
  await userEvent.click(await screen.findByRole('button', { name: 'Review trial' }))
  const trial = screen.getByRole('button', { name: 'Start 60-second trial' })
  expect(trial).toBeDisabled()
  type('Type the workload name', 'backup.service')
  type('Reason for this change', 'Validate the backup endpoints.')
  await userEvent.click(trial)
  expect(change).toHaveBeenCalledWith(expect.objectContaining({
    action: 'trial', revision: 'review-4', generation: 'fixture-generation-01',
  }))
  expect(change.mock.calls[0]?.[0].operation_id).toMatch(/^[a-z0-9-]{36}$/u)
  await userEvent.click(await screen.findByRole('button', { name: 'Review confirmation' }))
  const confirm = screen.getByRole('button', { name: 'Keep enforcement' })
  expect(confirm).toBeDisabled()
  type('Type the workload name', 'backup.service')
  type('Reason for this change', 'Verified both endpoints.')
  await userEvent.click(confirm)
  expect(await screen.findByText('Enforced', { exact: true })).toBeVisible()
})

it('edits an unobserved dependency and its fixed UTC expiry without starting a trial', async () => {
  const client = createFixtureClient()
  const change = vi.spyOn(client.egress, 'update')
  await renderAt(path, client)
  await userEvent.click(await screen.findByRole('button', { name: 'Edit allowlist' }))
  await userEvent.click(screen.getByRole('button', { name: 'Add destination' }))
  const row = screen.getAllByRole('group', { name: /Destination [0-9]/u }).at(-1)
  if (!row) throw new Error('Missing new destination')
  fireEvent.change(within(row).getByLabelText('IP address'), { target: { value: '2001:db8::9' } })
  fireEvent.change(within(row).getByLabelText('TCP port'), { target: { value: '8443' } })
  fireEvent.change(within(row).getByLabelText('Expires at (UTC, optional)'), { target: { value: '2026-12-02T13:30' } })
  type('Reason for this change', 'Temporary archive endpoint.')
  await userEvent.click(screen.getByRole('button', { name: 'Save allowlist' }))
  expect(change).toHaveBeenCalledTimes(1)
  expect(change.mock.calls[0]?.[0].action).toBe('save')
  expect(change.mock.calls[0]?.[0].rules).toContainEqual({ address: '2001:db8::9', port: 8443, expires_at: '2026-12-02T13:30:00.000Z' })
})

it('withholds changes from readers, replay and alerts for a different workload generation', async () => {
  const client = createFixtureClient()
  client.canOperate = () => Promise.resolve(false)
  await renderAt(path, client)
  expect(await screen.findByText(/open the operator link/i)).toHaveTextContent(/standard error.*operator\.url in the data directory/)
  expect(screen.queryByRole('button', { name: 'Review trial' })).toBeNull()
  cleanup()
  await renderAt(path + '&generation=retired-generation', createFixtureClient())
  expect(await screen.findByText(/different workload generation/i)).toBeVisible()
  expect(screen.queryByRole('button', { name: 'Review trial' })).toBeNull()
})

it('invalidates the seal after a conflict and requires fresh review', async () => {
  const client = createFixtureClient()
  const change = vi.spyOn(client.egress, 'update').mockRejectedValueOnce(new ProblemError({ status: 409, title: 'Review changed' }))
  await renderAt(path, client)
  await userEvent.click(await screen.findByRole('button', { name: 'Review trial' }))
  type('Type the workload name', 'backup.service')
  type('Reason for this change', 'Reviewed this generation.')
  await userEvent.click(screen.getByRole('button', { name: 'Start 60-second trial' }))
  expect(await screen.findByRole('alert')).toHaveTextContent(/review changed/i)
  expect(screen.queryByRole('button', { name: 'Start 60-second trial' })).toBeNull()
  expect(change).toHaveBeenCalledTimes(1)
})

it('keeps controls closed when the service cannot offer an operation on the selected workload', async () => {
  const client = createFixtureClient()
  const original = client.egress.read
  client.egress.read = async (...args) => ({ ...await original(...args), actions: [] })
  await renderAt(path, client)
  expect(await screen.findByText('8 allowed')).toBeVisible()
  expect(screen.queryByRole('button', { name: 'Review trial' })).toBeNull()
  expect(screen.queryByRole('button', { name: 'Edit allowlist' })).toBeNull()
})

it('keeps the new workload in observation after an operator approves monitoring', async () => {
  const client = createFixtureClient()
  await renderAt('/protection/egress?target=systemd%3Aarchive.service', client)
  await userEvent.click(await screen.findByRole('button', { name: 'Review observation' }))
  type('Type the workload name', 'archive.service')
  type('Reason for this change', 'Collect initial connection evidence.')
  await userEvent.click(screen.getByRole('button', { name: 'Apply in observation' }))
  expect(await screen.findByText('Observing', { exact: true })).toBeVisible()
  expect(screen.getByText('Insufficient history for this preview.')).toBeVisible()
  expect(screen.queryByRole('button', { name: 'Review trial' })).toBeNull()
})

it('reviews an older fixed UTC interval and rejects a window longer than one day', async () => {
  const client = createFixtureClient()
  const read = vi.spyOn(client.egress, 'read')
  await renderAt(path, client)
  await screen.findByLabelText('Observation window')
  await select('Observation window', 'custom')
  type('From (UTC)', '2026-11-20T12:00')
  type('Until (UTC)', '2026-11-22T12:00')
  const apply = screen.getByRole('button', { name: 'Apply window' })
  expect(apply).toBeDisabled()
  type('Until (UTC)', '2026-11-20T14:00')
  await userEvent.click(apply)
  expect(await screen.findByText('Insufficient history for this preview.')).toBeVisible()
  expect(read.mock.calls.at(-1)?.[0]).toMatchObject({ from: '2026-11-20T12:00:00.000Z', until: '2026-11-20T14:00:00.000Z' })
})

it('can switch workloads on a deep link when the detail response lists only its selected target', async () => {
  const client = createFixtureClient()
  const read = client.egress.read
  client.egress.read = async (...args) => {
    const view = await read(...args)
    return view.target ? { ...view, targets: [view.target] } : view
  }
  await renderAt(path, client)
  await screen.findByText('8 allowed')
  expect(screen.getByRole('option', { name: 'archive.service · systemd' })).toBeInTheDocument()
  await select('Workload', 'systemd:archive.service')
  expect(await screen.findByText('Inactive', { exact: true })).toBeVisible()
})

it('opens Firewall from main navigation and identifies simulated actions before a workload is selected', async () => {
  const app = await renderAt('/events', createFixtureClient())
  const mainNav = within(screen.getByRole('navigation', { name: 'Main' }))
  await userEvent.click(mainNav.getByRole('link', { name: 'Firewall' }))
  expect(app.location().pathname).toBe('/protection/egress')
  expect(mainNav.getByRole('link', { current: 'page' })).toHaveAccessibleName('Firewall')
  expect(screen.getByRole('heading', { name: 'Firewall', level: 1 })).toBeVisible()
  expect(await screen.findByText('Simulated firewall data. Changes apply only to this demo.')).toBeVisible()
})

it.each([
  ['replay', 'Recorded data from replay.'],
  ['stored', 'Stored firewall records.'],
  ['demo', 'Simulated firewall records from the bundled demo.'],
  ['live', 'Data from the local host.'],
] as const)('identifies %s on workload deep links', async (source, words) => {
  const client = createFixtureClient()
  const read = client.egress.read
  client.egress.read = async (...args) => ({ ...await read(...args), data_source: source })
  await renderAt(path, client)
  expect(await screen.findByText(words)).toBeVisible()
  expect(screen.getByRole('link', { current: 'page' })).toHaveAccessibleName('Firewall')
  expect(screen.queryByText('Simulated firewall data. Changes apply only to this demo.')).toBeNull()
})

it('initializes custom UTC bounds from the latest preview when switching after a preset change', async () => {
  const client = createFixtureClient()
  const baseRead = client.egress.read
  client.egress.read = async (q) => {
    const view = await baseRead(q)
    if (q?.from && q.until && Date.parse(q.until) - Date.parse(q.from) > 6 * 3600_000) {
      return { ...view, preview: { ...view.preview, from: '2026-11-24T08:00:00Z', until: '2026-11-25T08:00:00Z' } }
    }
    return view
  }
  await renderAt(path, client)
  await screen.findByLabelText('Observation window')
  await select('Observation window', '1440')
  await select('Observation window', 'custom')
  expect(screen.getByLabelText('From (UTC)')).toHaveValue('2026-11-24T08:00')
  expect(screen.getByLabelText('Until (UTC)')).toHaveValue('2026-11-25T08:00')
})
