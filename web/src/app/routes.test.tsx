import { screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import type { ConsoleClient } from '@/api/client'
import type { AuditApi } from '@/api/pending/audit'
import type { DeskApi } from '@/api/pending/desk'
import type { GraphsApi } from '@/api/pending/graphs'
import type { HealthApi } from '@/api/pending/health'
import type { PoliciesApi } from '@/api/pending/policies'
import type { SettingsApi } from '@/api/pending/settings'
import { NOT_CONNECTED } from '@/api/testkit'
import { createUnavailable } from '@/api/unavailable'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

// The fixtures answer for these areas; an area that is not configured says so in the server's words.
const PENDING: [string, string, string, () => ConsoleClient][] = [
  ['/health', NOT_CONNECTED.heading, 'Health', () => ({ ...createFixtureClient(), health: createUnavailable<HealthApi>('health', NOT_CONNECTED) })],
  ['/audit', NOT_CONNECTED.heading, 'Audit log', () => ({ ...createFixtureClient(), audit: createUnavailable<AuditApi>('audit', NOT_CONNECTED) })],
  [
    '/settings',
    NOT_CONNECTED.heading,
    'Settings',
    () => ({ ...createFixtureClient(), settings: createUnavailable<SettingsApi>('settings', NOT_CONNECTED) }),
  ],
]

describe('the routes', () => {
  // The fixtures answer for the policies; production does not, and the screens say so.
  it.each([
    ['/policies', 'Policies'],
    ['/policies/shadow-write-guard', 'Policy shadow-write-guard'],
    ['/policies/shadow-write-guard/enforce', 'Confirm enforcement'],
  ])('%s shows its area without the policies backend and sets the title', async (path, title) => {
    await renderAt(path, { ...createFixtureClient(), policies: createUnavailable<PoliciesApi>('policies', NOT_CONNECTED) })
    expect(await screen.findByRole('heading', { name: NOT_CONNECTED.heading })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 1, name: title })).toBeInTheDocument()
    expect(screen.getByText('Not configured')).toBeInTheDocument()
    expect(document.title).toBe(`${title} · Ometsuke`)
  })

  it.each(PENDING)('%s shows its area without its backend and sets the title', async (path, heading, title, client) => {
    await renderAt(path, client())
    expect(await screen.findByRole('heading', { name: heading })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 1, name: title })).toBeInTheDocument()
    expect(screen.getByText('Not configured')).toBeInTheDocument()
    expect(document.title).toBe(`${title} · Ometsuke`)
  })

  // The fixtures answer for the desk; production does not, and the screens say so.
  it.each([
    ['/decisions', 'Decisions'],
    ['/decisions/0142', 'Case 0142'],
  ])('%s shows its area without the decisions backend and sets the title', async (path, title) => {
    await renderAt(path, { ...createFixtureClient(), desk: createUnavailable<DeskApi>('decisions', NOT_CONNECTED) })
    expect(await screen.findByRole('heading', { name: NOT_CONNECTED.heading })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 1, name: title })).toBeInTheDocument()
    expect(screen.getByText('Not configured')).toBeInTheDocument()
    expect(document.title).toBe(`${title} · Ometsuke`)
  })

  it('/graphs shows its area without the graphs backend and sets the title', async () => {
    await renderAt('/graphs', { ...createFixtureClient(), graphs: createUnavailable<GraphsApi>('graphs', NOT_CONNECTED) })
    expect(await screen.findByRole('heading', { name: NOT_CONNECTED.heading })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 1, name: 'Decision graphs' })).toBeInTheDocument()
    expect(screen.getByText('Not configured')).toBeInTheDocument()
    expect(document.title).toBe('Decision graphs · Ometsuke')
  })

  it('names an address without a page', async () => {
    await renderAt('/nowhere', createFixtureClient())
    expect(screen.getByRole('heading', { level: 1, name: 'Not found' })).toBeInTheDocument()
    expect(screen.getByText('There is no page at this address.')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Open the ledger' })).toHaveAttribute('href', '/events')
    expect(document.title).toBe('Not found · Ometsuke')
  })

  it('shows hostile text in an address as text', async () => {
    await renderAt('/decisions/%3Cimg%20src=x%3E', createFixtureClient())
    expect(await screen.findByRole('heading', { level: 1, name: 'Case <img src=x>' })).toBeInTheDocument()
    expect(await screen.findByRole('alert')).toHaveTextContent('Not found')
    expect(document.querySelector('main img')).toBeNull()
  })
})
