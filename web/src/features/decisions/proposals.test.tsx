import { screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { createFixtureClient } from '@/fixtures/client'
import { fixtureProposals } from '@/fixtures/proposals'
import { renderAt } from '@/test/render'

describe('Agent proposals and case policy drafts', () => {
  it('renders non-binding MCP recommendations on a case when present', async () => {
    const client = createFixtureClient()
    client.proposals = fixtureProposals({
      recommendations: {
        '0142': [
          {
            id: 1,
            case_id: 142,
            agent_name: 'triage-agent',
            verdict: 'review',
            summary: 'Check container image hash before isolating.',
            created_at: '2026-11-25T14:02:20Z',
          },
        ],
      },
    })
    await renderAt('/decisions/0142', client)
    expect(await screen.findByRole('heading', { name: 'Agent recommendations' })).toBeVisible()
    expect(screen.getByText('triage-agent')).toBeVisible()
    expect(screen.getByText('Check container image hash before isolating.')).toBeVisible()
    expect(screen.getByRole('link', { name: 'Draft unproven policy' })).toHaveAttribute('href', '/policies/load?case=0142')
  })

  it('prefills LoadForm with a case policy draft via ?case=', async () => {
    await renderAt('/policies/load?case=0142', createFixtureClient())
    const yaml = await screen.findByLabelText<HTMLTextAreaElement>('TracingPolicy, as YAML')
    expect(yaml.value).toContain('ometsuke-case-0142-watch')
    expect(yaml.value).toContain('value: monitor')
  })

  it('lists unproven agent policy drafts in CatalogPicker and opens them via ?draft=', async () => {
    const client = createFixtureClient()
    client.proposals = fixtureProposals({
      drafts: [
        {
          name: 'agent-watch-tmp',
          agent_name: 'mcp-observer',
          yaml: 'apiVersion: cilium.io/v1alpha1\nkind: TracingPolicy\nmetadata:\n  name: agent-watch-tmp\n',
          reason: 'Observe /tmp binaries connecting out',
          standing: 'unproven',
          mode: 'monitor',
          created_at: '2026-11-25T14:02:20Z',
        },
      ],
    })
    await renderAt('/policies/load?catalog=1', client)
    expect(await screen.findByRole('heading', { name: 'Agent policy drafts (Unproven)' })).toBeVisible()
    expect(screen.getByText('agent-watch-tmp')).toBeVisible()
    expect(screen.getByRole('link', { name: 'Review and seal in watch mode' })).toHaveAttribute('href', '/policies/load?draft=agent-watch-tmp')
  })
})
