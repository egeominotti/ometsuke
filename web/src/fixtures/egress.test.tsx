import { fireEvent, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it } from 'vitest'
import { createFixtureClient } from './client'
import { fixturePreview } from './egress-preview'
import { renderAt } from '@/test/render'

const target = 'systemd:backup.service'
const path = '/protection/egress?target=' + encodeURIComponent(target)

it('previews edited pairs at each attempt time and excludes the upper bound of the window', async () => {
  const client = createFixtureClient()
  await renderAt(path, client)
  const evidence = within(await screen.findByRole('region', { name: 'Historical TCP evidence' }))
  expect(evidence.getByText('8 allowed')).toBeVisible()
  await userEvent.click(screen.getByRole('button', { name: 'Edit allowlist' }))
  const first = within(screen.getByRole('group', { name: 'Destination 1' }))
  fireEvent.change(first.getByLabelText('IP address'), { target: { value: '::ffff:198.51.100.24' } })
  fireEvent.change(first.getByLabelText('TCP port'), { target: { value: '443' } })
  fireEvent.change(first.getByLabelText('Expires at (UTC, optional)'), { target: { value: '2026-11-25T13:42' } })
  fireEvent.change(screen.getByLabelText('Reason for this change'), { target: { value: 'Review a temporary connection.' } })
  await userEvent.click(screen.getByRole('button', { name: 'Save allowlist' }))

  expect(await evidence.findByText('1 allowed')).toBeVisible()
  expect(evidence.getByText('9 outside policy')).toBeVisible()
  await userEvent.click(evidence.getByRole('button', { name: '198.51.100.24 · TCP 443' }))
  expect(evidence.getAllByText('Would deny')).toHaveLength(2)

  await userEvent.selectOptions(screen.getByLabelText('Observation window'), 'custom')
  fireEvent.change(screen.getByLabelText('From (UTC)'), { target: { value: '2026-11-25T13:41' } })
  fireEvent.change(screen.getByLabelText('Until (UTC)'), { target: { value: '2026-11-25T13:42' } })
  await userEvent.click(screen.getByRole('button', { name: 'Apply window' }))
  const filtered = within(await screen.findByRole('region', { name: 'Historical TCP evidence' }))
  expect(await filtered.findByText('0 outside policy')).toBeVisible()
  expect(filtered.getByText('1 allowed')).toBeVisible()
  await userEvent.click(filtered.getByRole('button', { name: '198.51.100.24 · TCP 443' }))
  expect(filtered.getByText('Would deny')).toBeVisible()
})

it('counts an unknown recorded verdict and an unsaved allowlist as unknown without losing attempts', async () => {
  const client = createFixtureClient()
  const source = await client.egress.read({ target })
  const sample = source.destinations[0]!.attempts[0]!
  sample.verdict = 'unknown'
  expect(fixturePreview(source).preview).toMatchObject({ allowed: 4, outside: 2, unknown: 4, insufficient: false })
  source.rules = []
  expect(fixturePreview(source).preview).toMatchObject({ allowed: 0, outside: 0, unknown: 10, insufficient: false })
  const empty = fixturePreview(source, '2026-11-25T13:00:00Z', '2026-11-25T13:12:00Z')
  expect(empty.preview).toMatchObject({ unknown: 0, insufficient: true })
  expect(empty.destinations).toHaveLength(0)
})
