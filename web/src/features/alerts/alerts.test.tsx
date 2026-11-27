import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

it('opens each ledger record behind an alert and explains its evidence', async () => {
  await renderAt('/alerts', createFixtureClient())
  expect(await screen.findByRole('link', { name: 'Alert' })).toHaveAttribute('aria-current', 'page')
  const record = within(await screen.findByRole('article', { name: /temporary executable/i }))
  expect(record.getByText('high')).toBeVisible()
  expect(record.getByText('25 Nov 14:02:11Z')).toBeVisible()
  expect(record.getByText('Delivered · 1 attempt')).toBeVisible()
  await userEvent.click(record.getByRole('button', { name: 'Review evidence' }))
  expect(record.getByRole('link', { name: 'entry-02' })).toHaveAttribute('href', '/events?entry=entry-02')
  expect(record.getByRole('link', { name: 'entry-01' })).toHaveAttribute('href', '/events?entry=entry-01')
  expect(record.getByRole('link', { name: 'Explain this alert' })).toHaveAttribute('href', '/assist?section=alerts&alert_id=db6a7f57d976bc0fb1bcebe46f81174d1f7b7a7b8474e53224c9e54a6ba90c53')
})

it('saves the webhook with masked input and keeps the stored address when disabling delivery', async () => {
  const user = userEvent.setup()
  const client = createFixtureClient()
  await renderAt('/alerts', client)
  await user.click(await screen.findByRole('button', { name: 'Edit delivery' }))
  const address = screen.getByLabelText('Webhook URL')
  expect(address).toHaveAttribute('type', 'password')
  expect(address).toHaveValue('')
  await user.type(address, 'https://hooks.example.test/secret-path')
  await user.click(screen.getByRole('button', { name: 'Save delivery settings' }))
  expect(await screen.findByText('hooks.example.test')).toBeVisible()
  expect(screen.queryByDisplayValue(/secret-path/)).toBeNull()
  await user.click(screen.getByRole('button', { name: 'Edit delivery' }))
  await user.click(screen.getByRole('checkbox', { name: 'Enable webhook delivery' }))
  await user.click(screen.getByRole('button', { name: 'Save delivery settings' }))
  expect(await screen.findByText('Off')).toBeVisible()
  expect(await client.alerts.read()).toMatchObject({ settings: { enabled: false, destination_host: 'hooks.example.test' } })
})

it('keeps the empty alert list readable without an operator session', async () => {
  const client = createFixtureClient()
  client.canOperate = () => Promise.resolve(false)
  client.alerts = { ...client.alerts, read: () => Promise.resolve({ settings: { enabled: false, destination_host: '', revision: 'initial' }, alerts: [] }) }
  await renderAt('/alerts', client)
  expect(await screen.findByText('No alerts recorded')).toBeVisible()
  expect(screen.getByText(/operator link/i)).toBeVisible()
  expect(screen.queryByRole('button', { name: 'Edit delivery' })).toBeNull()
})

it('asks about the selected alert without including an unsaved webhook address', async () => {
  const user = userEvent.setup()
  const client = createFixtureClient()
  const ask = vi.spyOn(client, 'assist')
  await renderAt('/alerts', client)
  await user.click(await screen.findByRole('button', { name: 'Review evidence' }))
  await user.click(screen.getByRole('button', { name: 'Edit delivery' }))
  await user.type(screen.getByLabelText('Webhook URL'), 'https://new.example.test/private-token')
  await user.click(screen.getByRole('button', { name: 'AI help' }))
  const panel = within(screen.getByRole('dialog', { name: 'AI help' }))
  await user.type(panel.getByLabelText('Ask a question'), 'What was recorded?')
  await user.click(panel.getByRole('button', { name: 'Ask AI' }))
  expect(ask).toHaveBeenCalledWith({ section: 'alerts', alert_id: 'db6a7f57d976bc0fb1bcebe46f81174d1f7b7a7b8474e53224c9e54a6ba90c53', question: 'What was recorded?' })
})

it('keeps the first revision when an operator tries to retain a destination that changed', async () => {
  const user = userEvent.setup()
  const client = createFixtureClient()
  await renderAt('/alerts', client)
  await user.click(await screen.findByRole('button', { name: 'Edit delivery' }))
  const original = (await client.alerts.read()).settings
  await client.alerts.update({ enabled: true, webhook_url: 'https://rotated.example.test/updated', expected_revision: original.revision })
  await user.click(screen.getByRole('checkbox', { name: 'Enable webhook delivery' }))
  await user.click(screen.getByRole('button', { name: 'Save delivery settings' }))
  expect(await screen.findByRole('alert')).toHaveTextContent('Delivery settings changed')
  expect((await client.alerts.read()).settings).toMatchObject({ enabled: true, destination_host: 'rotated.example.test' })
  await user.click(screen.getByRole('button', { name: 'Review current settings' }))
  expect(await screen.findByText('rotated.example.test')).toBeVisible()
  await user.click(screen.getByRole('button', { name: 'Edit delivery' }))
  expect(screen.getByRole('checkbox', { name: 'Enable webhook delivery' })).toBeChecked()
})

it('opens the original workload generation and time window from an egress alert', async () => {
  const client = createFixtureClient()
  const current = await client.alerts.read()
  const first = current.alerts[0]
  if (!first) throw new Error('Missing fixture alert')
  client.alerts.read = () => Promise.resolve({ ...current, alerts: [{ ...first, evidence_ids: [], egress: {
    key: 'systemd:backup.service', generation: 'fixture-generation-01', address: '198.51.100.24', port: 443,
    revision: 'policy-4', count: 2, last: '2026-11-25T13:42:00Z',
  } }] })
  await renderAt('/alerts', client)
  await userEvent.click(await screen.findByRole('button', { name: 'Review evidence' }))
  await userEvent.click(screen.getByRole('link', { name: 'Review workload egress' }))
  expect(await screen.findByText(/window ends at the alert/i)).toHaveTextContent('25 Nov 13:42:00Z')
  expect(screen.getByText('2 outside policy')).toBeVisible()
})
