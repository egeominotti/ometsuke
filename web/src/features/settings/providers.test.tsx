import { focusManager } from '@tanstack/react-query'
import { act, fireEvent, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

const original = {
  revision: 'first', judge: 'jev' as const,
  llm: { provider: 'openai-chat', model: 'old-model', base_url: 'https://original.example/v1', format: 'schema', has_key: true },
  jev: { base_url: 'https://judge.example', has_key: true }, liquid: { base_url: 'https://liquid.example', has_key: false },
  budget_usd: '3', when_out: 'person' as const,
}

async function open(editable: boolean, initial = original, read = () => Promise.resolve(initial)) {
  const client = createFixtureClient()
  const save = vi.fn().mockResolvedValue({ ...original, revision: 'second', llm: { ...original.llm, model: 'deepseek-flash', base_url: 'https://api.deepseek.com', format: 'json' } })
  const settings = { ...client.settings, providers: read, saveProviders: save }
  await renderAt('/settings', { ...client, canOperate: () => Promise.resolve(editable), settings })
  await userEvent.click(await screen.findByRole('link', { name: 'Model providers' }))
  await screen.findByLabelText('Language model endpoint')
  return save
}

it('requires a fresh credential decision for a new destination and submits only the keys the operator changed', async () => {
  const save = await open(true)
  await userEvent.click(screen.getByRole('button', { name: 'Use DeepSeek preset' }))
  expect(screen.getByLabelText('Model identifier')).toHaveValue('deepseek-flash')
  expect(screen.getByLabelText('Language model endpoint')).toHaveValue('https://api.deepseek.com')
  const submit = screen.getByRole('button', { name: 'Save settings' })
  expect(submit).toBeDisabled()
  await userEvent.selectOptions(screen.getByLabelText('Language model credential'), 'replace')
  fireEvent.change(screen.getByLabelText('New language model API key'), { target: { value: 'synthetic-test-value' } })
  await userEvent.click(submit)
  expect(save).toHaveBeenCalledWith({
    revision: 'first', judge: 'jev', budget_usd: '3', when_out: 'person',
    llm: { base_url: 'https://api.deepseek.com', model: 'deepseek-flash', provider: 'openai-chat', format: 'json', key: 'synthetic-test-value' },
    jev: { base_url: 'https://judge.example' }, liquid: { base_url: 'https://liquid.example' },
  })
  expect(await screen.findByText('Model settings saved.')).toBeInTheDocument()
  expect(screen.queryByDisplayValue('synthetic-test-value')).not.toBeInTheDocument()
  expect(JSON.stringify([localStorage, sessionStorage])).not.toContain('synthetic-test-value')
})

it('makes the settings inspectable without offering to save in a read-only session', async () => {
  const save = await open(false)
  expect(screen.getByLabelText('Language model endpoint')).toBeDisabled()
  expect(screen.getByText(/Open the operator link/)).toBeVisible()
  expect(screen.queryByRole('button', { name: 'Save settings' })).toBeNull()
  expect(save).not.toHaveBeenCalled()
})

it('starts a previously disabled model with a visible response format', async () => {
  const save = await open(true, { ...original, llm: { provider: 'off', model: '', base_url: '', format: '', has_key: false } })
  await userEvent.selectOptions(screen.getByLabelText('API protocol'), 'ollama')
  fireEvent.change(screen.getByLabelText('Model identifier'), { target: { value: 'local-model' } })
  fireEvent.change(screen.getByLabelText('Language model endpoint'), { target: { value: 'http://127.0.0.1:11434' } })
  await userEvent.click(screen.getByRole('button', { name: 'Save settings' }))
  expect(save).toHaveBeenCalledWith(expect.objectContaining({ llm: { provider: 'ollama', model: 'local-model', base_url: 'http://127.0.0.1:11434', format: 'schema' } }))
})

it.each([false, true])('refreshes the server revision on focus and preserves dirty fields (editing=%s)', async (editing) => {
  let current = original
  const save = await open(editing, original, () => Promise.resolve(current))
  const limit = screen.getByLabelText('Daily limit (USD)')
  if (editing) fireEvent.change(limit, { target: { value: '6' } })
  current = { ...original, revision: 'newer', budget_usd: '7' }
  try {
    await act(async () => {
      focusManager.setFocused(false)
      focusManager.setFocused(true)
      await Promise.resolve()
    })
    if (editing) {
      expect(await screen.findByRole('alert')).toHaveTextContent('Another operator changed these settings')
      expect(limit).toHaveValue('6')
      expect(screen.getByRole('button', { name: 'Save settings' })).toBeDisabled()
      await userEvent.click(screen.getByRole('button', { name: 'Reload saved settings' }))
    }
    expect(await screen.findByDisplayValue('7')).toBe(limit)
    expect(save).not.toHaveBeenCalled()
  } finally {
    focusManager.setFocused(undefined)
  }
})

it('offers keyless operation only for the local language model and explains how to enable a judge', async () => {
  await open(true)
  const model = screen.getByLabelText<HTMLSelectElement>('Language model credential')
  const clearLabel = (select: HTMLSelectElement) => select.querySelector('option[value="clear"]')?.textContent
  expect(clearLabel(model)).toBe('Clear key')
  expect(clearLabel(screen.getByLabelText('jev credential'))).toBe('Clear key')
  expect(clearLabel(screen.getByLabelText('Liquid AI credential'))).toBe('Clear key')
  fireEvent.change(screen.getByLabelText('Language model endpoint'), { target: { value: 'http://127.0.0.1:11434' } })
  expect(clearLabel(model)).toBe('Use without a key')
  fireEvent.change(screen.getByLabelText('Language model endpoint'), { target: { value: 'https://127.example.org' } })
  expect(clearLabel(model)).toBe('Clear key')
  expect(screen.getByText(/Configure an API key before selecting a judge/)).toBeVisible()
})
