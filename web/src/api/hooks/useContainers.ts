import { useQuery } from '@tanstack/react-query'
import type { components } from '../generated/schema'
import { useClient } from '../provider'
import { type Loadable, toLoadable } from './loadable'

/** Where the cache keeps the containers. */
export const CONTAINERS_KEY = ['containers'] as const

/** The containers the ledger has seen, in the order the API sent them. */
export function useContainers(): Loadable<components['schemas']['Container'][]> {
  const client = useClient()
  return toLoadable(useQuery({ queryKey: CONTAINERS_KEY, queryFn: ({ signal }) => client.ledger.containers(signal) }))
}
