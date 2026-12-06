import { useQuery } from '@tanstack/react-query'
import type { ConsoleClient } from '../client'
import type { components } from '../generated/schema'
import { useClient } from '../provider'
import { messageOf } from './loadable'

type Entry = components['schemas']['Entry']

/** The API's largest page. */
const PAGE = 500
/** The most entries read for a container (Decision 10): the marks of its tree are made of them. */
export const CAP = 2000

interface Read {
  entries: Entry[]
  truncated: boolean
}

async function read(client: ConsoleClient, container: string, signal: AbortSignal): Promise<Read> {
  const entries: Entry[] = []
  let before: string | undefined
  for (;;) {
    const page = await client.ledger.entries({ container, before, limit: PAGE }, signal)
    entries.push(...page.entries)
    // An empty page that names a next one would never end; it is taken as the end.
    if (page.next === null || page.entries.length === 0) return { entries, truncated: false }
    if (entries.length >= CAP) return { entries: entries.slice(0, CAP), truncated: true }
    before = page.next
  }
}

const NONE: Entry[] = []

/** Where the cache keeps the entries of a container, as the address names it. */
export const containerEntriesKey = (containerId: string | undefined) => ['container-entries', containerId] as const

export interface ContainerEntries {
  entries: Entry[]
  /** True when the container has more entries than were read. */
  truncated: boolean
  status: 'loading' | 'ready' | 'error'
  message?: string
  retry(): void
}

/**
 * Every entry of a container, newest first, in pages of 500 until the ledger has no more or 2,000
 * are read. Without an id nothing is asked and the status stays `loading`.
 */
export function useContainerEntries(containerId: string | undefined): ContainerEntries {
  const client = useClient()
  const query = useQuery({
    queryKey: containerEntriesKey(containerId),
    queryFn: ({ signal }) => read(client, containerId as string, signal),
    enabled: containerId !== undefined,
  })
  const retry = () => void query.refetch()
  if (query.data !== undefined) {
    return {
      entries: query.data.entries,
      truncated: query.data.truncated,
      status: 'ready',
      message: query.isError ? messageOf(query.error) : undefined,
      retry,
    }
  }
  if (query.isError) return { entries: NONE, truncated: false, status: 'error', message: messageOf(query.error), retry }
  return { entries: NONE, truncated: false, status: 'loading', retry }
}
