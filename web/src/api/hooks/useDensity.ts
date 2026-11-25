import { useQuery } from '@tanstack/react-query'
import type { components } from '../generated/schema'
import { useClient } from '../provider'
import { type Loadable, toLoadable } from './loadable'

const EVERY = 30_000

/** The counts behind the density strip, read again every 30 seconds. */
export function useDensity(): Loadable<components['schemas']['Density']> {
  const client = useClient()
  return toLoadable(
    useQuery({
      queryKey: ['density'],
      queryFn: ({ signal }) => client.ledger.density(signal),
      refetchInterval: EVERY,
    }),
  )
}
