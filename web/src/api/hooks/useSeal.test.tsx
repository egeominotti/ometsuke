import { QueryClient } from '@tanstack/react-query'
import { act, renderHook } from '@testing-library/react'
import type { ReactNode } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { createFixtureClient } from '../../fixtures/client'
import { MissingTokenError, ProblemError } from '../client'
import { ClientProvider } from '../provider'
import { OPEN_THE_LINK } from './loadable'
import { NO_REASON, requireReason, useSeal } from './useSeal'

const client = createFixtureClient()
const wrapper = ({ children }: { children: ReactNode }) => <ClientProvider client={client}>{children}</ClientProvider>

function deferred(): { promise: Promise<void>; resolve(): void; reject(error: unknown): void } {
  let resolve = () => undefined as void
  let reject: (error: unknown) => void = () => undefined
  const promise = new Promise<void>((settle, fail) => {
    resolve = settle
    reject = fail
  })
  return { promise, resolve, reject }
}

const settled = () => act(async () => new Promise((settle) => setTimeout(settle, 0)))

describe('useSeal', () => {
  it('needs a reason: it says why, moves to the field and calls nothing', () => {
    const { result } = renderHook(() => useSeal<'reason'>(), { wrapper })
    const field = { current: document.createElement('textarea') }
    document.body.append(field.current)
    const call = vi.fn(() => Promise.resolve())
    act(() => result.current.run([requireReason('  \n ', field)], call, () => undefined))
    expect(result.current.problem).toEqual({ kind: 'reason', message: NO_REASON })
    expect(result.current.problemOf('reason')?.message).toBe(NO_REASON)
    expect(result.current.problemOf('failure')).toBeUndefined()
    expect(field.current).toHaveFocus()
    expect(call).not.toHaveBeenCalled()
    field.current.remove()
  })

  it('says the first check that fails, and only that one', () => {
    const { result } = renderHook(() => useSeal<'reason' | 'name'>(), { wrapper })
    const call = vi.fn(() => Promise.resolve())
    const checks = [
      { kind: 'reason' as const, ok: true, message: 'r' },
      { kind: 'name' as const, ok: false, message: 'Type it exactly.' },
    ]
    act(() => result.current.run(checks, call, () => undefined))
    expect(result.current.problem).toEqual({ kind: 'name', message: 'Type it exactly.' })
    expect(call).not.toHaveBeenCalled()
  })

  it('ignores a second press while the seal is on its way, even in the same moment', async () => {
    const { result } = renderHook(() => useSeal<'reason'>(), { wrapper })
    const pending = deferred()
    const call = vi.fn(() => pending.promise)
    const done = vi.fn()
    act(() => {
      result.current.run([], call, done)
      result.current.run([], call, done)
    })
    expect(result.current.busy).toBe(true)
    act(() => result.current.run([], call, done))
    expect(call).toHaveBeenCalledOnce()
    pending.resolve()
    await settled()
    expect(done).toHaveBeenCalledOnce()
  })

  it('never calls again once a seal is recorded, while the page is still on its way out', async () => {
    const { result } = renderHook(() => useSeal<'reason'>(), { wrapper })
    const call = vi.fn(() => Promise.resolve())
    const done = vi.fn()
    act(() => result.current.run([], call, done))
    await settled()
    expect(done).toHaveBeenCalledOnce()
    act(() => result.current.run([], call, done))
    await settled()
    expect(call).toHaveBeenCalledOnce()
    expect(done).toHaveBeenCalledOnce()
    expect(result.current.busy).toBe(true)
  })

  it('does not move a person who left before the seal was recorded, and still refreshes what it changed', async () => {
    const invalidate = vi.fn()
    const { result, unmount } = renderHook(() => useSeal<'reason'>({ invalidate: [['pending', 'desk'], ['instruments']] }), { wrapper })
    const spy = vi.spyOn(QueryClient.prototype, 'invalidateQueries').mockImplementation((filters) => {
      invalidate(filters)
      return Promise.resolve()
    })
    const pending = deferred()
    const done = vi.fn()
    act(() => result.current.run([], () => pending.promise, done))
    unmount()
    pending.resolve()
    await settled()
    expect(done).not.toHaveBeenCalled()
    expect(invalidate.mock.calls).toEqual([[{ queryKey: ['pending', 'desk'] }], [{ queryKey: ['instruments'] }]])
    spy.mockRestore()
  })

  it('keeps a failure as its own kind, with the API sentence, and can be pressed again', async () => {
    const { result } = renderHook(() => useSeal<'reason'>(), { wrapper })
    const done = vi.fn()
    act(() => result.current.run([], () => Promise.reject(new ProblemError({ title: 'Seal refused', status: 409 })), done))
    await settled()
    expect(result.current.problem).toEqual({ kind: 'failure', message: 'Seal refused' })
    expect(result.current.problemOf('reason')).toBeUndefined()
    expect(result.current.busy).toBe(false)
    act(() => result.current.run([], () => Promise.reject(new Error('down')), done))
    await settled()
    expect(result.current.problemOf('failure')?.message).toBe('Ometsuke did not answer. Try again.')
    expect(done).not.toHaveBeenCalled()
  })
  it('takes a call that throws before it returns a promise as a failure, and can be pressed again', async () => {
    const { result } = renderHook(() => useSeal<'reason'>(), { wrapper })
    const done = vi.fn()
    act(() =>
      result.current.run(
        [],
        () => {
          throw new ProblemError({ title: 'Seal refused', status: 409 })
        },
        done,
      ),
    )
    await settled()
    expect(result.current.problem).toEqual({ kind: 'failure', message: 'Seal refused' })
    expect(result.current.busy).toBe(false)
    const call = vi.fn(() => Promise.resolve())
    act(() => result.current.run([], call, done))
    await settled()
    expect(call).toHaveBeenCalledOnce()
    expect(done).toHaveBeenCalledOnce()
  })

  it('says to open the link when the console holds no token, or one from an earlier run, and retries nothing', async () => {
    const { result } = renderHook(() => useSeal<'reason'>(), { wrapper })
    const done = vi.fn()
    const stale = new ProblemError({ title: 'Console token refused', status: 403, code: 'forbidden_token' })
    for (const failure of [new MissingTokenError(), stale]) {
      const call = vi.fn(() => Promise.reject(failure))
      act(() => result.current.run([], call, done))
      await settled()
      expect(result.current.problem).toEqual({ kind: 'failure', message: OPEN_THE_LINK })
      expect(call).toHaveBeenCalledOnce()
    }
    expect(OPEN_THE_LINK).toBe('Open the operator link for this run. Ometsuke prints it to standard error by default. In file mode, read operator.url in the data directory.')
    expect(done).not.toHaveBeenCalled()
  })
})
