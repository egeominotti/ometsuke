import { act } from '@testing-library/react'
import type { ReactNode } from 'react'
import { vi } from 'vitest'
import type { components } from '../generated/schema'
import { createHttpClient } from '../http/client'
import { ClientProvider } from '../provider'
import { FakeEventSource, makeEntry } from '../testkit'

export type Entry = components['schemas']['Entry']
export type Answer = { entries: Entry[]; next: string | null }

export const ids = (rows: Entry[]) => rows.map((r) => r.id)

/** A ledger whose list answers come from `answer`; every list request is recorded. */
export function setup(answer: (url: URL) => Answer | Response = () => ({ entries: [makeEntry('a')], next: null }), delayMs = 0) {
  const requests: URL[] = []
  const order: string[] = []
  const fetch = vi.fn((input: Request) => {
    const url = new URL(input.url)
    requests.push(url)
    order.push('list')
    const out = answer(url)
    const response = () =>
      out instanceof Response
        ? out
        : new Response(JSON.stringify(out), { headers: { 'content-type': 'application/json' } })
    return delayMs ? new Promise<Response>((r) => setTimeout(() => r(response()), delayMs)) : Promise.resolve(response())
  })
  const client = createHttpClient({
    fetch: fetch as unknown as typeof globalThis.fetch,
    openStream: (url) => {
      order.push('stream')
      return FakeEventSource.open(url)
    },
  })
  const wrapper = ({ children }: { children: ReactNode }) => <ClientProvider client={client}>{children}</ClientProvider>
  return { requests, order, wrapper, source: () => FakeEventSource.instances.at(-1)! }
}

export async function settle(ms = 20) {
  await act(async () => {
    for (let spent = 0; spent < ms; spent += 5) await vi.advanceTimersByTimeAsync(5)
  })
}
