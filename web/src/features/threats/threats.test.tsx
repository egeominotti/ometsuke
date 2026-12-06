import { screen, within } from '@testing-library/react'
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

it('omits remote node routing for local hub stories, links policies, and adds host quick links on IncidentTimelinePage', async () => {
  const client = createFixtureClient()
  const base = await client.incidents.timeline()
  const containerStory = base.stories[0]!
  client.incidents = {
    timeline: () =>
      Promise.resolve({
        scanned: 25,
        stories: [
          { ...containerStory, id: 'local-container', node: 'local-hub-hostname' },
          {
            ...containerStory,
            id: 'local-host',
            scope: 'host-only-box',
            scope_kind: 'host',
            node: 'local-hub-hostname',
            container_id: '',
          },
        ],
      }),
  }
  await renderAt('/threats/timeline', client)
  const isolate = await screen.findByRole('link', { name: 'Isolate container' })
  expect(isolate.getAttribute('href')).toBe('/actions/execute?kind=isolate-container&container=9c41d07be2a1f3c5d8e0b7a6c4f2e1d')
  expect(screen.queryByRole('link', { name: 'Node detail' })).toBeNull()
  expect(screen.getByRole('link', { name: 'ometsuke-credential-theft' })).toHaveAttribute('href', '/policies/ometsuke-credential-theft')
  await (await import('@testing-library/user-event')).default.click(screen.getByRole('button', { name: /host-only-box/ }))
  const story = within(screen.getByRole('article', { name: 'Incident story host-only-box' }))
  expect(story.getByRole('link', { name: 'Ledger events' })).toHaveAttribute('href', '/events')
  expect(story.getByRole('link', { name: 'DFIR sweep' })).toHaveAttribute('href', '/forensics')
})
