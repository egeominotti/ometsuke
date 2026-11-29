import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

describe('Curated policy and graph catalogs', () => {
  it('lists all 5 curated monitor-first policies and opens LoadForm pre-populated', async () => {
    await renderAt('/policies/load?catalog=1', createFixtureClient())
    expect(await screen.findByText('Anomalous egress')).toBeInTheDocument()
    expect(screen.getByText('Reverse shell connections')).toBeInTheDocument()
    const links = screen.getAllByRole('link', { name: 'Review and load in watch mode' })
    expect(links).toHaveLength(5)
    await userEvent.click(links[4]!)
    const yamlField = await screen.findByLabelText<HTMLTextAreaElement>('TracingPolicy, as YAML')
    expect(yamlField.value).toContain('ometsuke-reverse-shell')
  })

  it('lists curated decision graph templates on /graphs/catalog', async () => {
    await renderAt('/graphs/catalog', createFixtureClient())
    expect(await screen.findByText('Container escape')).toBeInTheDocument()
    expect(screen.getByText('Credential theft')).toBeInTheDocument()
    expect(screen.getByText('Reverse shell')).toBeInTheDocument()
  })
})
