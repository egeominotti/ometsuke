import type { QueryClient, QueryKey } from '@tanstack/react-query'

/** A pre-subscription snapshot can miss entries that the newly opened stream will never send. */
export async function refetchOnStreamOpen(queries: QueryClient, queryKey: QueryKey): Promise<void> {
  const active = { queryKey, exact: true, type: 'active' } as const
  if (queries.isFetching(active)) await queries.cancelQueries(active)
  await queries.refetchQueries(active, { cancelRefetch: false })
}
