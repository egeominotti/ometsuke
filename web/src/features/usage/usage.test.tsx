import { fireEvent, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

it('reads provider usage for the active UTC dates and distinguishes missing and estimated tokens', async () => {
  const client = createFixtureClient()
  const usage = vi.spyOn(client, 'modelUsage')
  await renderAt('/model-usage', client)
  const totals = await screen.findByRole('table', { name: 'Token counts' })
  expect(usage).toHaveBeenCalledWith('2026-11-19', '2026-11-25')
  expect(within(totals).getByRole('row', { name: 'Input 120 64 1' })).toBeVisible()
  const groups = screen.getByRole('table', { name: 'Usage by provider, model and operation' })
  expect(within(groups).getByRole('row', { name: /OpenAI Chat.*local-analyst.*Section question/ })).toBeVisible()
  const recent = screen.getByRole('table', { name: 'Recent calls' })
  expect(within(recent).getByRole('row', { name: /Upstream error/ })).toHaveTextContent('Unknown')
  expect(within(recent).getByRole('row', { name: /Judgment/ })).toHaveTextContent('64 estimated')
  expect(within(recent).getByRole('row', { name: /Upstream error/ })).toHaveTextContent('partial')
  await userEvent.selectOptions(screen.getByLabelText('Provider protocol'), 'jev')
  expect(await within(screen.getByRole('table', { name: 'Token counts' })).findByRole('row', { name: 'Input 0 64 0' })).toBeVisible()
  expect(usage).toHaveBeenLastCalledWith('2026-11-19', '2026-11-25', { protocol: 'jev' })
  expect(screen.getByRole('table', { name: 'Recent calls' })).not.toHaveTextContent('Upstream error')
  await userEvent.selectOptions(screen.getByLabelText('Provider protocol'), '')
  await userEvent.selectOptions(screen.getByLabelText('Date range'), 'custom')
  fireEvent.change(screen.getByLabelText('From, UTC'), { target: { value: '2025-10-01' } })
  fireEvent.change(screen.getByLabelText('Through, UTC'), { target: { value: '2026-11-25' } })
  expect(screen.getByRole('button', { name: 'Apply dates' })).toBeDisabled()
  fireEvent.change(screen.getByLabelText('Through, UTC'), { target: { value: '2025-10-02' } })
  await userEvent.click(screen.getByRole('button', { name: 'Apply dates' }))
  expect(await screen.findByText('No provider calls were recorded in this period.')).toBeVisible()
  expect(usage).toHaveBeenLastCalledWith('2025-10-01', '2025-10-02')
})

it('keeps help scoped to the active UTC period and labels its coverage when the table is filtered', async () => {
  const client = createFixtureClient()
  const ask = vi.spyOn(client, 'assist')
  await renderAt('/model-usage', client)
  await screen.findByRole('table', { name: 'Recent calls' })
  await userEvent.selectOptions(screen.getByLabelText('Date range'), '1')
  await userEvent.selectOptions(screen.getByLabelText('Model'), 'local-analyst')
  await userEvent.click(screen.getByRole('button', { name: 'AI help' }))
  const panel = within(await screen.findByRole('dialog', { name: 'AI help' }))
  expect(panel.getByText(/AI help summarizes all providers and operations in the selected period/)).toBeVisible()
  const question = 'How do missing token counts affect the cost estimate?'
  await userEvent.click(await panel.findByRole('button', { name: question }))
  await userEvent.click(panel.getByRole('button', { name: 'Ask AI' }))
  expect(ask).toHaveBeenCalledWith({ section: 'settings', topic: 'model-usage', usage_from: '2026-11-25', usage_to: '2026-11-25', question })
})

it('averages only measured latencies and leaves interrupted or pending durations unknown', async () => {
  const client = createFixtureClient()
  const report = await client.modelUsage('2026-11-19', '2026-11-25')
  const attempt = report.recent[0]!
  client.modelUsage = () => Promise.resolve({ ...report, totals: { ...report.totals, duration_ms: 300, calls: 3, latency_samples: 1 },
    recent: [{ ...attempt, outcome: 'interrupted', duration_ms: 0, duration_known: false }] })
  await renderAt('/model-usage', client)
  const panel = within(await screen.findByRole('region', { name: 'Period totals' }))
  expect(panel.getByText('300 ms')).toBeVisible()
  const recent = within(screen.getByRole('table', { name: 'Recent calls' }))
  const row = within(recent.getByRole('row', { name: /Interrupted/ }))
  expect(row.getByRole('cell', { name: 'Unknown' })).toBeVisible()
})
