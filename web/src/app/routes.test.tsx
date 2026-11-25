import { screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

const PENDING = [
  ['/decisions', 'No cases yet', 'Decisions'],
  ['/decisions/0142', 'No cases yet', 'Case 0142'],
  ['/graphs', 'No decision graphs yet', 'Decision graphs'],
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

  it('names an address without a page', async () => {
    await renderAt('/nowhere', createFixtureClient())
    expect(screen.getByRole('heading', { level: 1, name: 'Not found' })).toBeInTheDocument()
    expect(screen.getByText('There is no page at this address.')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Open the ledger' })).toHaveAttribute('href', '/events')
    expect(document.title).toBe('Not found · Ometsuke')
  })

  it('shows hostile text in an address as text', async () => {
    await renderAt('/decisions/%3Cimg%20src=x%3E', createFixtureClient())
    expect(screen.getByRole('heading', { level: 1, name: 'Case <img src=x>' })).toBeInTheDocument()
    expect(document.querySelector('main img')).toBeNull()
  })
})
