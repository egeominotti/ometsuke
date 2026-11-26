import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import type { ConsoleClient } from '@/api/client'
import type { components } from '@/api/generated/schema'
import type { DeskApi } from '@/api/pending/desk'
import type { HealthApi } from '@/api/pending/health'
import type { PoliciesApi } from '@/api/pending/policies'
import { NOT_CONNECTED } from '@/api/testkit'
import { createUnavailable } from '@/api/unavailable'
import { createFixtureClient } from '@/fixtures/client'
import { param, renderAt } from '@/test/render'

type Density = components['schemas']['Density']

const watch = () => screen.getByRole('region', { name: 'The watch' })
const sentence = () => within(watch()).getByText(/the kernel reported/, { selector: 'p' })
const latest = () => screen.getByRole('table', { name: 'Latest entries' })

function withPolicies(client: ConsoleClient, rows: { name: string; to: string; mode: string; note: string }[]): ConsoleClient {
  return { ...client, policies: { ...client.policies, overview: () => Promise.resolve({ clause: [], rows }) } }
}

/** Waits until every section has its answer. */
async function shown(): Promise<void> {
  await waitFor(() => expect(within(latest()).getAllByRole('row').length).toBeGreaterThan(0))
  await waitFor(() => expect(document.querySelector('[aria-busy="true"]')).toBeNull())
}

function withDensity(client: ConsoleClient, density: () => Promise<Density>): ConsoleClient {
  return { ...client, ledger: { ...client.ledger, density } }
}

/** The recording's counts: 11 entries, the last bucket 7 low and 1 critical. */
function recording(): Density {
  const from = Date.parse('2026-11-25T13:47:30Z')
  const buckets = Array.from({ length: 30 }, (_, i) => ({
    start: new Date(from + i * 30_000).toISOString(),
    low: i === 29 ? 7 : [21, 23, 26].includes(i) ? 1 : 0,
    medium: 0,
    high: 0,
    critical: i === 29 ? 1 : 0,
  }))
  return { from: '2026-11-25T13:47:30Z', until: '2026-11-25T14:02:30Z', bucket_seconds: 30, total: 11, buckets }
}

const pending = (client: ConsoleClient): ConsoleClient => ({
  ...client,
  now: () => new Date('2026-11-25T16:00:00Z'),
  desk: createUnavailable<DeskApi>('decisions', { heading: 'Desk unavailable', text: 'The desk could not be read.' }),
  policies: createUnavailable<PoliciesApi>('policies', NOT_CONNECTED),
  health: createUnavailable<HealthApi>('health', NOT_CONNECTED),
})

describe('the overview', () => {
  it('says what the kernel reported, in the mockup\'s text nodes', async () => {
    await renderAt('/', createFixtureClient())
    await shown()
    expect(sentence()).toHaveTextContent(
      'In the last 15 minutes the kernel reported 6,180 events through 5 policies. None were lost. Two cases are awaiting review.',
    )
    // Main:32: one text node per run of words, the count in mono, the loss in success, the desk a link.
    const nodes = [...sentence().childNodes].map((n) => n.textContent)
    expect(nodes).toEqual([
      'In the last 15 minutes the kernel reported ',
      '6,180',
      ' events through 5 policies. ',
      'None were lost.',
      ' ',
      'Two cases are awaiting review.',
    ])
    expect(within(sentence()).getByText('6,180')).toHaveClass('font-mono')
    expect(within(sentence()).getByText('None were lost.')).toHaveClass('text-success')
    expect(within(sentence()).getByRole('link', { name: 'Two cases are awaiting review.' })).toHaveAttribute('href', '/decisions')
    expect(document.title).toBe('Overview · Ometsuke')
  })

  it('draws the strip, its axis and its legend', async () => {
    await renderAt('/', createFixtureClient())
    await shown()
    expect(within(watch()).getByText('Each column is 30 seconds, each square about 50 events.')).toBeInTheDocument()
    for (const label of ['13:47', '13:52', '13:57', '14:02 UTC']) expect(within(watch()).getByText(label)).toBeInTheDocument()
    const columns = watch().querySelectorAll('[aria-hidden="true"] > div')
    expect(columns).toHaveLength(30)
    expect(columns[29]?.querySelectorAll('[data-level="high"]')).toHaveLength(3)
  })

  it('puts the two cases on the desk, the first framed with the primary action', async () => {
    await renderAt('/', createFixtureClient())
    await shown()
    const desk = screen.getByRole('region', { name: 'Cases awaiting review' })
    const cases = within(desk).getAllByRole('article')
    expect(cases).toHaveLength(2)
    expect(cases.map((c) => c.getAttribute('data-ticks'))).toEqual(['true', 'false'])
    expect(within(cases[0]!).getByText('14:02:11.482Z, checkout-api')).toBeInTheDocument()
    expect(within(cases[0]!).getByRole('heading', { level: 3, name: 'A downloaded binary was executed and called out' })).toBeInTheDocument()
    expect(within(cases[0]!).getByRole('link', { name: 'Read the case' })).toHaveAttribute('data-variant', 'primary')
    expect(within(cases[1]!).getByRole('link', { name: 'Read the case' })).toHaveAttribute('data-variant', 'outline')
    expect(within(cases[1]!).getByText(/^legitimate administration/)).toHaveTextContent('legitimate administration 0.52, uncertain')
    expect(within(desk).getByRole('link', { name: 'All decisions' })).toHaveAttribute('href', '/decisions')
  })

  it('lists the five policies with their standing', async () => {
    await renderAt('/', createFixtureClient())
    await shown()
    const policies = screen.getByRole('region', { name: 'Policies' })
    const rows = within(policies).getAllByRole('link').filter((a) => a.getAttribute('href')?.startsWith('/policies/'))
    expect(rows).toHaveLength(5)
    expect(rows[0]).toHaveAttribute('href', '/policies/tmp-binary-connect')
    expect(rows[3]).toHaveTextContent('etc-file-integrity4 of 5 hooks attachedpartial')
    expect(rows[4]?.querySelector('[data-standing]')).toHaveAttribute('data-standing', 'not loaded')
    expect(within(policies).getByRole('link', { name: 'Manage' })).toHaveAttribute('href', '/policies')
  })

  it('shows the six latest entries with their container', async () => {
    await renderAt('/', createFixtureClient())
    await shown()
    const rows = within(latest()).getAllByRole('row')
    expect(rows).toHaveLength(6)
    expect(rows[0]).toHaveTextContent('14:02:11.482Zcritical/tmp/.x/kworkerd --pool 203.0.113.7:444452714checkout-apitmp-binary-connect')
    expect(within(rows[4]!).getByText('billing-worker')).toBeInTheDocument()
    expect(within(rows[5]!).getByText('host')).toBeInTheDocument()
    expect(screen.getByText('Live')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Open the ledger' })).toHaveAttribute('href', '/events')
  })

  it('gives one accessible name to the section and one to its table', async () => {
    await renderAt('/', createFixtureClient())
    await shown()
    expect(screen.getByRole('region', { name: 'Latest from policies' })).toContainElement(latest())
    expect(screen.queryByRole('region', { name: 'Latest entries' })).toBeNull()
    // The panel the table scrolls in takes the focus, under a name of its own.
    expect(screen.getByRole('region', { name: 'Table of the latest entries' })).toHaveAttribute('tabindex', '0')
  })

  it('tells a screen reader what the strip draws', async () => {
    await renderAt('/', createFixtureClient())
    await shown()
    expect(within(watch()).getByText(/^By severity:/)).toHaveTextContent(
      'By severity: 5,930 low, 100 medium, 150 high or critical. High or critical events came in the 30 seconds from 14:02:00Z.',
    )
    expect(within(watch()).getByText(/^By severity:/)).toHaveClass('sr-only')
  })

  it('prints a policy standing it does not know as it came, in a neutral look', async () => {
    const client = withPolicies(createFixtureClient(), [{ name: 'quarantine', to: '/policies/quarantine', mode: 'quarantined', note: 'new' }])
    await renderAt('/', client)
    await shown()
    const policies = screen.getByRole('region', { name: 'Policies' })
    const word = within(policies).getByText('quarantined')
    expect(word).toHaveClass('text-ink-muted')
    expect(word.className).not.toMatch(/undefined/)
    expect(policies.querySelector('[data-standing]')).toHaveAttribute('data-standing', 'quarantined')
  })

  it('prints control characters in a case by name, the number of a hop too', async () => {
    const client = createFixtureClient()
    const base = await client.desk.overview()
    client.desk.overview = () =>
      Promise.resolve({ ...base, cases: [{ ...base.cases[0]!, hops: [{ text: 'judged', value: '0.9\u202e4' }] }] })
    await renderAt('/', client)
    await shown()
    expect(screen.getByText('0.9⟨U+202E⟩4')).toBeInTheDocument()
  })

  it('shows the desk and the policies as loading while they are read', async () => {
    const client = createFixtureClient()
    client.desk.overview = () => new Promise(() => {})
    client.policies.overview = () => new Promise(() => {})
    await renderAt('/', client)
    const desk = screen.getByRole('region', { name: 'Cases awaiting review' })
    const policies = screen.getByRole('region', { name: 'Policies' })
    expect(within(desk).getByRole('status')).toHaveTextContent('Reading the cases')
    expect(within(policies).getByRole('status')).toHaveTextContent('Reading the policies')
  })

  it('chooses the watch window and puts it in the address', async () => {
    const app = await renderAt('/?keep=yes', createFixtureClient())
    await shown()
    await userEvent.click(screen.getByRole('button', { name: 'Last 15 minutes' }))
    const menu = screen.getByRole('menu')
    expect(within(menu).getByRole('menuitemradio', { name: 'Last 15 minutes' })).toHaveAttribute('aria-checked', 'true')
    await userEvent.click(within(menu).getByRole('menuitemradio', { name: 'Last 30 minutes' }))
    expect(param(app, 'window_seconds')).toBe('1800')
    expect(param(app, 'keep')).toBe('yes')
    await waitFor(() => expect(sentence()).toHaveTextContent('In the last 30 minutes'))
    expect(within(watch()).getByText(/Each column is 1 minute/)).toBeInTheDocument()
  })

  it('restores a supported window from a direct address', async () => {
    await renderAt('/?window_seconds=3600', createFixtureClient())
    await shown()
    expect(screen.getByRole('button', { name: 'Last 60 minutes' })).toBeInTheDocument()
    expect(sentence()).toHaveTextContent('In the last 60 minutes')
    expect(within(watch()).getByText(/Each column is 2 minutes/)).toBeInTheDocument()
  })

  it('uses the default for an unsupported window in the address', async () => {
    await renderAt('/?window_seconds=75', createFixtureClient())
    await shown()
    expect(screen.getByRole('button', { name: 'Last 15 minutes' })).toBeInTheDocument()
    expect(sentence()).toHaveTextContent('In the last 15 minutes')
  })

  it('leaves out the clauses of the areas that are not available', async () => {
    await renderAt('/', pending(withDensity(createFixtureClient(), () => Promise.resolve(recording()))))
    await shown()
    expect(sentence()).toHaveTextContent(/^In the 15 minutes before 14:02 UTC the kernel reported 11 events\.$/)
    expect(within(watch()).getByText('Each column is 30 seconds, each square one event.')).toBeInTheDocument()
    expect(within(screen.getByRole('region', { name: 'Cases awaiting review' })).getByText('Desk unavailable.')).toBeInTheDocument()
    expect(within(screen.getByRole('region', { name: /^Policies$/ })).getByText('Not connected to Tetragon.')).toBeInTheDocument()
    expect(screen.getAllByText('Not configured')).toHaveLength(2)
    expect(screen.getByRole('link', { name: 'All decisions' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Manage' })).toBeInTheDocument()
  })

  it('says "no events" and "1 event"', async () => {
    const empty = { ...recording(), total: 0, buckets: [] }
    await renderAt('/', withDensity(pending(createFixtureClient()), () => Promise.resolve(empty)))
    await shown()
    expect(sentence()).toHaveTextContent(/^In the 15 minutes before 14:02 UTC the kernel reported no events\.$/)
  })

  it('says "1 event" for one', async () => {
    const one = { ...recording(), total: 1 }
    await renderAt('/', withDensity(pending(createFixtureClient()), () => Promise.resolve(one)))
    await shown()
    expect(sentence()).toHaveTextContent(/^In the 15 minutes before 14:02 UTC the kernel reported 1 event\.$/)
  })

  it('is busy while the counts are read', async () => {
    await renderAt('/', withDensity(createFixtureClient(), () => new Promise<Density>(() => {})))
    expect(watch()).toHaveAttribute('aria-busy', 'true')
    expect(within(watch()).getByRole('status')).toHaveTextContent('Reading the ledger')
  })

  it('offers to try again when the counts do not answer', async () => {
    let calls = 0
    const client = withDensity(createFixtureClient(), () => {
      calls += 1
      return calls <= 2 ? Promise.reject(new Error('offline')) : Promise.resolve(recording())
    })
    await renderAt('/', client)
    const alert = await within(watch()).findByRole('alert')
    expect(alert).toHaveTextContent('Ometsuke did not answer. Try again.')
    await userEvent.click(within(watch()).getByRole('button', { name: 'Try again' }))
    await waitFor(() => expect(sentence()).toHaveTextContent('11 events'))
  })

  it('shows a desk that does not answer as a failure it can retry', async () => {
    const client = createFixtureClient()
    client.desk.overview = () => Promise.reject(new Error('offline'))
    await renderAt('/', client)
    const desk = screen.getByRole('region', { name: 'Cases awaiting review' })
    expect(await within(desk).findByRole('alert')).toHaveTextContent('Ometsuke did not answer. Try again.')
  })
})
