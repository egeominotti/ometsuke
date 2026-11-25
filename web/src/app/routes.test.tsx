import { screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import type { DeskApi } from '@/api/pending/desk'
import type { GraphsApi } from '@/api/pending/graphs'
import type { PoliciesApi } from '@/api/pending/policies'
import { createUnavailable } from '@/api/unavailable'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

const PENDING = [
  ['/health', 'No health readings yet', 'Health'],
  ['/audit', 'Nothing has been sealed yet', 'Audit log'],
  ['/settings', 'Nothing to set yet', 'Settings'],
] as const

describe('the routes', () => {
  // The fixtures answer for the policies; production does not, and the screens say so.
  it.each([
    ['/policies', 'Policies'],
    ['/policies/shadow-write-guard', 'Policy shadow-write-guard'],
    ['/policies/shadow-write-guard/enforce', 'Confirm enforcement'],
  ])('%s shows its area without the policies backend and sets the title', async (path, title) => {
    await renderAt(path, { ...createFixtureClient(), policies: createUnavailable<PoliciesApi>('policies') })
    expect(await screen.findByRole('heading', { name: 'No policies to show yet' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 1, name: title })).toBeInTheDocument()
    expect(screen.getByText('Not available yet')).toBeInTheDocument()
    expect(document.title).toBe(`${title} · Ometsuke`)
  })

  it.each(PENDING)('%s shows its area and sets the title', async (path, heading, title) => {
    await renderAt(path, createFixtureClient())
    expect(screen.getByRole('heading', { name: heading })).toBeInTheDocument()
    expect(document.title).toBe(`${title} · Ometsuke`)
  })

  // The fixtures answer for the desk; production does not, and the screens say so.
  it.each([
    ['/decisions', 'Decisions'],
    ['/decisions/0142', 'Case 0142'],
  ])('%s shows its area without the decisions backend and sets the title', async (path, title) => {
    await renderAt(path, { ...createFixtureClient(), desk: createUnavailable<DeskApi>('decisions') })
    expect(await screen.findByRole('heading', { name: 'No cases yet' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 1, name: title })).toBeInTheDocument()
    expect(screen.getByText('Not available yet')).toBeInTheDocument()
    expect(document.title).toBe(`${title} · Ometsuke`)
  })

  it('/graphs shows its area without the graphs backend and sets the title', async () => {
    await renderAt('/graphs', { ...createFixtureClient(), graphs: createUnavailable<GraphsApi>('graphs') })
    expect(await screen.findByRole('heading', { name: 'No decision graphs yet' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 1, name: 'Decision graphs' })).toBeInTheDocument()
    expect(screen.getByText('Not available yet')).toBeInTheDocument()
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
