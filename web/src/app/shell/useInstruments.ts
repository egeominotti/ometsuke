import { useQuery } from '@tanstack/react-query'
import { useNewest } from '@/api/hooks/useNewest'
import type { Instruments } from '@/api/pending/status'
import { useClient } from '@/api/provider'
import { printable } from '@/domain/ids'

/**
 * How often the top bar asks for its instruments: as often as the server samples Tetragon's loss
 * counters (`DefaultInterval` in internal/app/healths/service.go), so a loss shows within one more.
 */
export const INSTRUMENTS_EVERY = 15_000

/** The instruments with every word made printable: the host is a node name from the events, the rest the server's. */
function printed(i: Instruments): Instruments {
  const reading = (r: Instruments['tetragon']) => r && { ...r, text: printable(r.text) }
  const text = (t: string | undefined) => (t === undefined ? undefined : printable(t))
  return { ...i, host: text(i.host), tetragon: reading(i.tetragon), lost: reading(i.lost), enforcing: text(i.enforcing), budget: text(i.budget) }
}

/**
 * What the top bar and the sidebar's badge show. One query serves both. The host is the status's
 * own; when the status names none (over HTTP it never does) it is the `node` of the newest entry,
 * whose query the overview's first-run check shares. `loading` is true until the first answers; a
 * failed answer reads as no instruments at all, which the bar prints as "not available". Every
 * word comes back printable (`printable`): a node name is event text.
 */
export function useInstruments(): { instruments: Instruments; loading: boolean } {
  const client = useClient()
  const query = useQuery({
    queryKey: ['instruments'],
    queryFn: ({ signal }) => client.status.instruments(signal),
    refetchInterval: INSTRUMENTS_EVERY,
  })
  const instruments = query.data ?? {}
  const fromNewest = !query.isPending && instruments.host === undefined
  const newest = useNewest(fromNewest)
  const node = newest.status === 'ready' ? newest.data?.node : undefined
  const host = instruments.host ?? (node === '' ? undefined : node)
  return {
    instruments: printed(host === undefined ? instruments : { ...instruments, host }),
    loading: query.isPending || (fromNewest && newest.status === 'loading'),
  }
}
