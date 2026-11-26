import { screen } from '@testing-library/react'
import { expect, it } from 'vitest'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

it('links an observed signal to its ledger entries and its own explanation and watch draft', async () => {
  await renderAt('/threats', createFixtureClient())
  expect(await screen.findByRole('heading', { name: 'Threat signals' })).toBeVisible()
  const explain = await screen.findByRole('link', { name: 'Explain with AI' })
  expect(explain).toHaveAttribute('href', '/assist?section=threats&signal_id=temporary-exec-tcp-sample')
  expect(screen.getByRole('link', { name: 'Draft a watch policy' })).toHaveAttribute('href', '/assist?section=policies&draft=1&signal_id=temporary-exec-tcp-sample')
  expect(screen.getByRole('link', { name: /Program start/ })).toHaveAttribute('href', expect.stringMatching(/^\/events\?entry=/))
})

it('reads the exact response policy for the current signal and requires manual validation', async () => {
  const client = createFixtureClient()
  const report = await client.threats()
  const sample = report.signals[0]!
  const draft = { name: 'watch-example', text: 'metadata:\n  name: watch-example\n' }
  client.threats = () => Promise.resolve({ ...report, signals: [{ ...sample, response_policy: draft }] })
  await renderAt('/policies/load?signal=' + sample.id, client)
  expect(await screen.findByLabelText('TracingPolicy, as YAML')).toHaveValue(draft.text)
  expect(screen.getByRole('button', { name: 'Check it against the schema' })).toBeVisible()
})

it('explains when the selected signal is no longer in the local sample', async () => {
  await renderAt('/policies/load?signal=missing', createFixtureClient())
  expect(await screen.findByText(/no longer available.*current sample/)).toBeVisible()
  expect(screen.queryByLabelText('TracingPolicy, as YAML')).toBeNull()
})
