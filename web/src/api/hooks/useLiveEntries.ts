import { useEffect, useRef } from 'react'
import type { components } from '../generated/schema'
import { useClient } from '../provider'

type Entry = components['schemas']['Entry']

export interface LiveEntries {
  onEntry(entry: Entry): void
  /** Reconcile the snapshot once the subscription is established, including after a reset. */
  onOpen(): void
}

/**
 * Follows the live stream for as long as the component is drawn, for a screen that keeps answers
 * fresh rather than listing entries (the tree). The handlers may change on every render.
 */
export function useLiveEntries(handlers: LiveEntries): void {
  const client = useClient()
  const latest = useRef(handlers)
  useEffect(() => {
    latest.current = handlers
  })
  useEffect(() => {
    const stream = client.ledger.stream({
      onEntry: (entry) => latest.current.onEntry(entry),
      onStatus: () => undefined,
      onOpen: () => latest.current.onOpen(),
      onReset() {},
    })
    return () => stream.close()
  }, [client])
}
