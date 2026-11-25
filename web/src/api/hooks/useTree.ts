import { useQuery } from '@tanstack/react-query'
import type { components } from '../generated/schema'
import { useClient } from '../provider'
import { type Loadable, toLoadable } from './loadable'

/** The process tree of a container; without an id nothing is asked and the answer stays `loading`. */
export function useTree(containerId: string | undefined): Loadable<components['schemas']['ProcessTree']> {
  const client = useClient()
  return toLoadable(
    useQuery({
      queryKey: ['tree', containerId],
      queryFn: ({ signal }) => client.ledger.tree(containerId as string, signal),
      enabled: containerId !== undefined,
    }),
  )
}
