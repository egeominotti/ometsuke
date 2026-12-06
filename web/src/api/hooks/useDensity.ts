import { useQuery } from '@tanstack/react-query'
import type { components } from '../generated/schema'
import { useClient } from '../provider'
import { type Loadable, toLoadable } from './loadable'

const EVERY = 30_000

/** The counts behind the density strip, read again every 30 seconds. */
export const liveDensityKey = (windowSeconds?: number) => ['density', 'live', windowSeconds] as const

export function useDensity(windowSeconds?: number, realtime = false): Loadable<components['schemas']['Density']> {
  const client = useClient()
  return toLoadable(
    useQuery({
      queryKey: realtime ? liveDensityKey(windowSeconds) : ['density', windowSeconds],
      queryFn: ({ signal }) => client.ledger.density(signal, windowSeconds, realtime),
      refetchInterval: realtime ? 2000 : EVERY,
    }),
  )
}
