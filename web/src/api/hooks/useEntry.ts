import { useQuery } from '@tanstack/react-query'
import { ProblemError } from '../client'
import type { components } from '../generated/schema'
import { useClient } from '../provider'
import { type Loadable, messageOf, toLoadable } from './loadable'

const GONE = 'This entry is no longer in the ledger.'

/** One entry with its context; without an id nothing is asked and the answer stays `loading`. */
export function useEntry(id: string | undefined): Loadable<components['schemas']['EntryDetail']> {
  const client = useClient()
  const query = useQuery({
    queryKey: ['entry', id],
    queryFn: ({ signal }) => client.ledger.entry(id as string, signal),
    enabled: id !== undefined,
  })
  return toLoadable(query, (error) =>
    error instanceof ProblemError && error.problem.status === 404 ? GONE : messageOf(error),
  )
}
