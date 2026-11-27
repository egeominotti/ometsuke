import { fireEvent, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'
import { ProblemError } from '@/api/client'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

async function openHelp() {
  const trigger = await screen.findByRole('button', { name: 'AI help' })
  await userEvent.click(trigger)
  const panel = within(screen.getByRole('dialog', { name: 'AI help' }))
  expect(panel.getByRole('heading', { name: 'AI help' })).toHaveFocus()
  return { panel, trigger }
}

it('helps configure providers without sending credentials or losing unsaved values', async () => {
  const client = createFixtureClient()
  const ask = vi.spyOn(client, 'assist').mockResolvedValue({
    model: 'test-model', claims: [{ text: 'Choose credentials for the new endpoint.', refs: [1] }],
    sources: [{ n: 1, label: 'Provider configuration guide' }],
  })
  await renderAt('/settings/providers', client)
  const budget = await screen.findByLabelText('Daily limit (USD)')
  fireEvent.change(budget, { target: { value: '7' } })
  await userEvent.selectOptions(screen.getByLabelText('Language model credential'), 'replace')
  const input = screen.getByLabelText('New language model API key')
  fireEvent.change(input, { target: { value: 'synthetic-unsaved-value' } })
  const { panel, trigger } = await openHelp()
  await userEvent.click(panel.getByRole('button', { name: /credential/i }))
  const question = panel.getByLabelText<HTMLTextAreaElement>('Ask a question').value
  expect(question).not.toBe('')
  expect(ask).not.toHaveBeenCalled()
  await userEvent.click(panel.getByRole('button', { name: 'Ask AI' }))
  expect(ask).toHaveBeenCalledWith({ section: 'providers', topic: 'provider-setup', question })
  expect(await panel.findByText('Choose credentials for the new endpoint.')).toBeVisible()
  expect(panel.getByRole('link', { name: 'Source 1' })).toBeVisible()
  await userEvent.keyboard('{Escape}')
  expect(trigger).toHaveFocus()
  expect(input).toHaveValue('synthetic-unsaved-value')
  expect(budget).toHaveValue('7')
})

it('offers a local guide and operator access instructions on an unknown address without sending that address', async () => {
  const client = createFixtureClient()
  client.canOperate = () => Promise.resolve(false)
  const ask = vi.spyOn(client, 'assist')
  await renderAt('/unknown/synthetic-private?token=fixture', client)
  const { panel } = await openHelp()
  expect(panel.getByRole('heading', { name: 'Page guide' })).toBeVisible()
  expect(await panel.findByText(/operator link/i)).toBeVisible()
  expect(panel.queryByRole('button', { name: 'Ask AI' })).toBeNull()
  expect(ask).not.toHaveBeenCalled()
})

it('keeps the guide and links to provider setup when a model is unavailable on a specific case', async () => {
  const client = createFixtureClient()
  const ask = vi.spyOn(client, 'assist').mockRejectedValue(new ProblemError({
    status: 503, title: 'Language model unavailable', code: 'not_configured', detail: 'Configure a language model.',
  }))
  await renderAt('/decisions/0142', client)
  const { panel } = await openHelp()
  await userEvent.type(await panel.findByLabelText('Ask a question'), 'Which evidence supports this proposal?')
  await userEvent.click(panel.getByRole('button', { name: 'Ask AI' }))
  expect(ask).toHaveBeenCalledWith({ section: 'decisions', topic: 'case-detail', case_id: '0142', question: 'Which evidence supports this proposal?' })
  expect(await panel.findByRole('alert')).toHaveTextContent('Configure a language model.')
  expect(panel.getByRole('link', { name: /Model provider settings/ })).toHaveAttribute('href', '/settings/providers')
  expect(panel.getByRole('heading', { name: 'Page guide' })).toBeVisible()
})

it('keeps draft questions and does not steal focus when the selected graph step changes', async () => {
  await renderAt('/graphs', createFixtureClient())
  const diagram = await screen.findByRole('region', { name: 'Decision diagram' })
  const nodes = within(within(diagram).getByRole('group', { name: 'Decision steps' }))
  const step = nodes.getByRole('button', { name: /Did it open a connection to the outside/ })
  const { panel } = await openHelp()
  const field = await panel.findByLabelText('Ask a question')
  fireEvent.change(field, { target: { value: 'Draft question about this step' } })
  step.focus()
  await userEvent.click(step)
  expect(panel.getByLabelText('Ask a question')).toHaveValue('Draft question about this step')
  expect(panel.getByRole('heading', { name: 'AI help' })).not.toHaveFocus()
})
