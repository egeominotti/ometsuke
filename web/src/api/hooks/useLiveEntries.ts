import { useEffect, useRef } from 'react'
import type { components } from '../generated/schema'
import { useClient } from '../provider'

type Entry = components['schemas']['Entry']

export interface LiveEntries {
  onEntry(entry: Entry): void
  /** The stream was reset or came back after a drop: entries may have been missed. */
  onGap(): void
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
    // The first open is the stream starting, not coming back: the answers were just read.
    let opened = false
    const stream = client.ledger.stream({
      onEntry: (entry) => latest.current.onEntry(entry),
      onStatus: () => undefined,
      onOpen: () => {
        if (opened) latest.current.onGap()
        opened = true
      },
      onReset: () => latest.current.onGap(),
    })
    return () => stream.close()
  }, [client])
}
