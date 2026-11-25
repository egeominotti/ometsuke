import { useQuery } from '@tanstack/react-query'
import type { Instruments } from '@/api/pending/status'
import { useClient } from '@/api/provider'

const EVERY = 30_000

/**
 * What the top bar and the sidebar's badge show. One query serves both. `loading` is true until the
 * first answer; a failed answer reads as no instruments at all, which the bar prints as "not available".
 */
export function useInstruments(): { instruments: Instruments; loading: boolean } {
  const client = useClient()
  const query = useQuery({
    queryKey: ['instruments'],
    queryFn: ({ signal }) => client.status.instruments(signal),
    refetchInterval: EVERY,
  })
  return { instruments: query.data ?? {}, loading: query.isPending }
}
