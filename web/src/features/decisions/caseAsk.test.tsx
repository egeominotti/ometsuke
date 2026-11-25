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
})
