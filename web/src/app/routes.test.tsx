import { screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import type { DeskApi } from '@/api/pending/desk'
import type { GraphsApi } from '@/api/pending/graphs'
import { createUnavailable } from '@/api/unavailable'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

const PENDING = [
  ['/policies', 'No policies to show yet', 'Policies'],
  ['/policies/shadow-write-guard', 'No policies to show yet', 'Policy shadow-write-guard'],
  ['/policies/shadow-write-guard/enforce', 'No policies to show yet', 'Confirm enforcement'],
  ['/health', 'No health readings yet', 'Health'],
  ['/audit', 'Nothing has been sealed yet', 'Audit log'],
  ['/settings', 'Nothing to set yet', 'Settings'],
] as const

describe('the routes', () => {
  it('shows Policies with its heading and its document title', async () => {
    await renderAt('/policies', createFixtureClient())
    expect(screen.getByRole('heading', { level: 1, name: 'Policies' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'No policies to show yet' })).toBeInTheDocument()
    expect(document.title).toBe('Policies · Ometsuke')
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
