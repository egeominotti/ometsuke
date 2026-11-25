import { useQuery } from '@tanstack/react-query'
import { useNewest } from '@/api/hooks/useNewest'
import type { Instruments } from '@/api/pending/status'
import { useClient } from '@/api/provider'

const EVERY = 30_000

/**
 * What the top bar and the sidebar's badge show. One query serves both. The host is the status's
 * own; when the status names none (over HTTP it never does) it is the `node` of the newest entry,
 * whose query the overview's first-run check shares. `loading` is true until the first answers; a
 * failed answer reads as no instruments at all, which the bar prints as "not available".
 */
export function useInstruments(): { instruments: Instruments; loading: boolean } {
  const client = useClient()
  const query = useQuery({
    queryKey: ['instruments'],
    queryFn: ({ signal }) => client.status.instruments(signal),
    refetchInterval: EVERY,
  })
  const instruments = query.data ?? {}
  const fromNewest = !query.isPending && instruments.host === undefined
  const newest = useNewest(fromNewest)
  const node = newest.status === 'ready' ? newest.data?.node : undefined
  const host = instruments.host ?? (node === '' ? undefined : node)
  return {
    instruments: host === undefined ? instruments : { ...instruments, host },
    loading: query.isPending || (fromNewest && newest.status === 'loading'),
  }
}
