import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'
import { ProblemError } from '@/api/client'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

it('submits a policy request on demand, cites evidence and opens an editable monitor-only draft', async () => {
  const client = createFixtureClient()
  const ask = vi.fn().mockResolvedValue({
    model: 'test-model', claims: [{ text: 'File opens were observed.', refs: [1] }],
    sources: [{ n: 1, label: 'Recorded file opens' }],
    draft: { activity: 'files', scope: 'exact', name: 'watch-app-settings', path: '/srv/app/settings.json' },
  })
  client.assist = ask
  const load = vi.spyOn(client.policies, 'load')
  const validate = vi.spyOn(client.policies, 'validate')
  await renderAt('/policies', client)
  await userEvent.click(await screen.findByRole('link', { name: 'Suggest a watch policy' }))
  await userEvent.type(await screen.findByLabelText('Your question'), 'Should I monitor /srv/app/settings.json?')
  expect(ask).not.toHaveBeenCalled()
  await userEvent.click(screen.getByRole('button', { name: 'Ask assistant' }))
  expect(ask).toHaveBeenCalledWith({ section: 'policies', question: 'Should I monitor /srv/app/settings.json?', draft_policy: true })
  expect(await screen.findByText('File opens were observed.')).toBeVisible()
  expect(screen.getByRole('link', { name: 'Source 1' })).toHaveAttribute('href', '#source-1')
  expect(within(screen.getByRole('region', { name: 'Sources' })).getByText('Recorded file opens')).toBeVisible()
  await userEvent.click(screen.getByRole('button', { name: 'Review policy draft' }))
  expect(await screen.findByLabelText('Absolute path')).toHaveValue('/srv/app/settings.json')
  expect(screen.getByLabelText('Policy name')).toHaveValue('watch-app-settings')
  expect(load).not.toHaveBeenCalled()
  expect(validate).not.toHaveBeenCalled()
})

it('shows how to get operator access and sends no question from a read-only session', async () => {
  const client = createFixtureClient()
  client.canOperate = () => Promise.resolve(false)
  const ask = vi.fn()
  client.assist = ask
  await renderAt('/assist?section=events&entry_id=entry-01', client)
  expect(await screen.findByText(/Open the operator link/)).toBeVisible()
  expect(screen.queryByRole('button', { name: 'Ask assistant' })).toBeNull()
  expect(ask).not.toHaveBeenCalled()
})

it('keeps the selected event attached to the question and offers model settings when the provider is missing', async () => {
  const client = createFixtureClient()
  const ask = vi.fn().mockRejectedValue(new ProblemError({
    title: 'Language model unavailable', status: 503, code: 'not_configured', detail: 'Configure a language model.',
  }))
  client.assist = ask
  await renderAt('/events?entry=entry-01', client)
  await userEvent.click(await screen.findByRole('link', { name: 'Ask assistant' }))
  await userEvent.type(await screen.findByLabelText('Your question'), 'What does this event show?')
  await userEvent.click(screen.getByRole('button', { name: 'Ask assistant' }))
  expect(ask).toHaveBeenCalledWith({ section: 'events', question: 'What does this event show?', entry_id: 'entry-01' })
  expect(await screen.findByRole('alert')).toHaveTextContent('Configure a language model.')
  expect(screen.getByRole('link', { name: 'Model provider settings' })).toHaveAttribute('href', '/settings/providers')
})

it.each([
  ['/assist?section=threats&signal_id=temporary-exec-test', { section: 'threats', signal_id: 'temporary-exec-test' }],
  ['/assist?section=policies&draft=1&signal_id=temporary-exec-test', { section: 'policies', draft_policy: true, signal_id: 'temporary-exec-test' }],
  ['/assist?section=graphs&graph_name=exec-in-container&graph_step=dropped', { section: 'graphs', graph_name: 'exec-in-container', graph_step: 'dropped' }],
] as const)('retains the selected evidence on %s', async (url, context) => {
  const client = createFixtureClient()
  const ask = vi.spyOn(client, 'assist')
  await renderAt(url, client)
  await userEvent.type(await screen.findByLabelText('Your question'), 'What should I check?')
  await userEvent.click(screen.getByRole('button', { name: 'Ask assistant' }))
  expect(ask).toHaveBeenCalledWith({ ...context, question: 'What should I check?' })
})
