/* A fixture client whose stream a test drives by hand, and counters of the reads a screen makes. */
import { act } from '@testing-library/react'
import { vi } from 'vitest'
import type { StreamHandlers } from '@/api/client'
import { makeEntry } from '@/api/testkit'
import { createFixtureClient } from '@/fixtures/client'
import { CHECKOUT } from '@/fixtures/ledger-events'

/** The fixture client with a stream the test drives, and spies on the reads the tree makes. */
export function driven() {
  const base = createFixtureClient()
  const streams: StreamHandlers[] = []
  const client = {
    ...base,
    ledger: {
      ...base.ledger,
      stream: (h: StreamHandlers) => {
        streams.push(h)
        h.onStatus({ state: 'live', perMinute: 0 })
        return { close: () => void streams.splice(streams.indexOf(h), 1) }
      },
    },
  }
  const tree = vi.spyOn(client.ledger, 'tree')
  const entries = vi.spyOn(client.ledger, 'entries')
  const containers = vi.spyOn(client.ledger, 'containers')
  const send = (container: string, id: string) =>
    act(() => {
      for (const h of streams) h.onEntry(makeEntry(id, { process: { ...makeEntry(id).process, container_id: container } }))
    })
  const reads = () => ({
    tree: tree.mock.calls.length,
    entries: entries.mock.calls.filter(([q]) => q.container === CHECKOUT).length,
    containers: containers.mock.calls.length,
  })
  return { client, streams, send, reads }
}

