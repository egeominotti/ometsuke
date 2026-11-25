import { type QueryKey, useQueryClient } from '@tanstack/react-query'
import type { components } from '../generated/schema'
import { namesContainer } from '../../domain/ids'
import { containerEntriesKey } from './useContainerEntries'
import { CONTAINERS_KEY } from './useContainers'
import { useLiveEntries } from './useLiveEntries'
import { useStaleOn } from './useStaleOn'
import { treeKey } from './useTree'

type Entry = components['schemas']['Entry']

/** The answers a live entry makes stale: none outside a container; the list for a container it does not hold. */
export function containerKeysFor(entry: Entry, listed: readonly { id: string }[] | undefined): QueryKey[] {
  const id = entry.process.container_id
  if (id === '' || listed === undefined || listed.some((c) => c.id === id)) return []
  return [CONTAINERS_KEY]
}

/**
 * Keeps the tree of the container an address names fresh on a live ledger: an entry of that
 * container reads its tree, its entries and the containers again, at most once a second; an entry
 * of a container not listed yet reads the containers. A gap in the stream reads all of them.
 */
export function useContainerFreshness(address: string | undefined, listed: readonly { id: string }[] | undefined): void {
  const queries = useQueryClient()
  const ours = (): QueryKey[] => (address === undefined ? [CONTAINERS_KEY] : [treeKey(address), containerEntriesKey(address), CONTAINERS_KEY])
  const stale = useStaleOn((entry) => {
    const id = entry.process.container_id
    if (address !== undefined && id !== '' && namesContainer(id, address)) return ours()
    return containerKeysFor(entry, listed)
  })
  useLiveEntries({
    onEntry: stale,
    onGap: () => {
      for (const queryKey of ours()) void queries.invalidateQueries({ queryKey, exact: true }, { cancelRefetch: false })
    },
  })
}
