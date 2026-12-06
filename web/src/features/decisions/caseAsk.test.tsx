import { act, fireEvent, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type { CaseAnswer } from '@/api/pending/desk'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

const GAUGE = '0.94 on a scale from 0 to 1. Below 0.15 is no, above 0.85 is yes, between them is uncertain.'

describe('the evidence of a case', () => {
  it('scrolls its table inside a named region the keyboard reaches', async () => {
    await renderAt('/decisions/0142', createFixtureClient())
    await screen.findByRole('img', { name: GAUGE })
    expect(screen.getByRole('region', { name: 'Table of the evidence' })).toHaveAttribute('tabindex', '0')
  })

  it('shows a clear empty state when a case has no supporting ledger entries', async () => {
    const client = createFixtureClient()
    const base = await client.desk.case('0142')
    vi.spyOn(client.desk, 'case').mockResolvedValue({ ...base, evidence: [] })
    await renderAt('/decisions/0142', client)
    expect(await screen.findByText('No supporting ledger entries were recorded for this case.')).toBeVisible()
    expect(screen.queryByRole('table', { name: 'Evidence' })).toBeNull()
  })
})

describe('asking the language model about a case', () => {
  it('asks once for two presses in the same moment, and says it is busy without leaving the focus', async () => {
    const client = createFixtureClient()
    let answer: (a: CaseAnswer) => void = () => undefined
    const ask = vi.spyOn(client.desk, 'ask').mockReturnValue(new Promise((settle) => (answer = settle)))
    await renderAt('/decisions/0142', client)
    await screen.findByRole('img', { name: GAUGE })
    const button = screen.getByRole('button', { name: 'Ask' })
    act(() => {
      fireEvent.click(button)
      fireEvent.click(button)
    })
    expect(ask).toHaveBeenCalledOnce()
    expect(button).toHaveAttribute('aria-disabled', 'true')
    expect(button).not.toBeDisabled()
    await act(async () => {
      answer({ question: 'q', answer: ['a'] })
      await Promise.resolve()
    })
    expect(button).not.toHaveAttribute('aria-disabled')
  })

  it('does not duplicate a newly asked answer after the case view refetches it', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    try {
      const client = createFixtureClient()
      const base = await client.desk.case('0142')
      const persisted: CaseAnswer = { question: 'Why did it connect?', answer: ['Because the script called curl.'] }
      let persistedAnswers = [...base.ask.answers]
      vi.spyOn(client.desk, 'case').mockImplementation(() => Promise.resolve({ ...base, ask: { ...base.ask, answers: persistedAnswers } }))
      vi.spyOn(client.desk, 'ask').mockImplementation(() => {
        persistedAnswers = [...persistedAnswers, persisted]
        return Promise.resolve(persisted)
      })
      await renderAt('/decisions/0142', client)
      await screen.findByRole('img', { name: GAUGE })
      fireEvent.change(screen.getByLabelText('Ask the language model about this case'), { target: { value: persisted.question } })
      fireEvent.click(screen.getByRole('button', { name: 'Ask' }))
      expect(await screen.findByText(persisted.question)).toBeVisible()
      await act(async () => {
        await vi.advanceTimersByTimeAsync(5_500)
      })
      expect(screen.getAllByText(persisted.question)).toHaveLength(1)
    } finally {
      vi.useRealTimers()
    }
  })

  it('invalidates the case query after asking a question on a sealed case', async () => {
    const client = createFixtureClient()
    const base = await client.desk.case('0142')
    const caseSpy = vi.spyOn(client.desk, 'case').mockResolvedValue({ ...base, status: 'sealed', canSeal: false })
    await renderAt('/decisions/0142', client)
    await screen.findByRole('img', { name: GAUGE })
    const readsBefore = caseSpy.mock.calls.length
    fireEvent.click(screen.getByRole('button', { name: 'Ask' }))
    await screen.findByText(/No other program was started from \/tmp/)
    expect(caseSpy.mock.calls.length).toBeGreaterThan(readsBefore)
  })
})
