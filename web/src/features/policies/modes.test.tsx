import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

describe('loading a policy under a seal', () => {
  it('validates the exact current text and records the load only after the operator gives a reason', async () => {
    const client = createFixtureClient()
    const validate = vi.fn(async () => Promise.resolve({ name: 'checked', problems: [], sealedAs: 'ada', schemaVersion: 'test-version' }))
    const load = vi.fn(async () => Promise.resolve({ name: 'checked' }))
    client.policies = { ...client.policies, validate, load }
    await renderAt('/policies/load', client)
    const text = await screen.findByLabelText('TracingPolicy, as YAML')
    await userEvent.type(text, 'example')
    await userEvent.click(screen.getByRole('button', { name: 'Check it against the schema' }))
    expect(await screen.findByText('It matches the Tetragon test-version schema.')).toBeVisible()
    expect(validate).toHaveBeenCalledWith('example')
    const reason = screen.getByLabelText('Reason, kept in the audit log')
    await userEvent.click(screen.getByRole('button', { name: 'Seal and load' }))
    expect(reason).toHaveFocus()
    expect(load).not.toHaveBeenCalled()
    await userEvent.type(reason, 'verify the counters')
    await userEvent.type(text, ' changed')
    expect(screen.queryByText('It matches the Tetragon test-version schema.')).not.toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Check it against the schema' }))
    await screen.findByText('It matches the Tetragon test-version schema.')
    await userEvent.click(screen.getByRole('button', { name: 'Seal and load' }))
    expect(load).toHaveBeenCalledExactlyOnceWith('example changed', 'verify the counters')
  })

  it('opens a kept copy as read-only', async () => {
    await renderAt('/policies/load?name=shadow-write-guard', createFixtureClient())
    expect(await screen.findByLabelText('TracingPolicy, as YAML')).toHaveAttribute('readonly')
  })

  it('wires aria-describedby on YAML and reason fields to their seal alerts', async () => {
    const client = createFixtureClient()
    client.policies = {
      ...client.policies,
      validate: vi.fn(async () => Promise.resolve({ name: 'checked', problems: [], sealedAs: 'ada', schemaVersion: '1.8.0' })),
    }
    await renderAt('/policies/load', client)
    const yaml = await screen.findByLabelText('TracingPolicy, as YAML')
    const reason = screen.getByLabelText('Reason, kept in the audit log')
    await userEvent.click(screen.getByRole('button', { name: 'Seal and load' }))
    expect(yaml).toHaveAttribute('aria-describedby', 'load-yaml-problem')
    await userEvent.type(yaml, 'example')
    await userEvent.click(screen.getByRole('button', { name: 'Check it against the schema' }))
    await screen.findByText('It matches the Tetragon 1.8.0 schema.')
    await userEvent.click(screen.getByRole('button', { name: 'Seal and load' }))
    expect(reason).toHaveAttribute('aria-describedby', 'load-reason-problem')
  })
})

describe('returning a policy to watching', () => {
  it('keeps the seal unavailable for a policy that is already watching', async () => {
    await renderAt('/policies/shadow-write-guard/watch', createFixtureClient())
    await screen.findByText('This policy cannot be returned to watching now.')
    expect(screen.queryByRole('button', { name: 'Confirm watch mode' })).not.toBeInTheDocument()
  })

  it('requires the exact policy name and reason before returning it to watching', async () => {
    const client = createFixtureClient()
    const act = vi.fn(async () => Promise.resolve())
    const preview = await client.policies.enforcePreview('shadow-write-guard')
    client.policies = { ...client.policies, returnToWatching: act, enforcePreview: () => Promise.resolve({ ...preview, canWatch: true }) }
    await renderAt('/policies/shadow-write-guard/watch', client)
    const reason = await screen.findByLabelText('Reason, kept in the audit log')
    await userEvent.type(reason, 'review its matches')
    await userEvent.click(screen.getByRole('button', { name: 'Confirm watch mode' }))
    const name = screen.getByLabelText('Type the policy name to confirm')
    expect(name).toHaveFocus()
    expect(act).not.toHaveBeenCalled()
    await userEvent.type(name, 'shadow-write-guard')
    await userEvent.click(screen.getByRole('button', { name: 'Confirm watch mode' }))
    expect(act).toHaveBeenCalledExactlyOnceWith('shadow-write-guard', 'review its matches')
  })
})
