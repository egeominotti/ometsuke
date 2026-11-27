import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { createContext, type ReactNode, useContext, useEffect, useMemo } from 'react'
import { type ConsoleClient, MissingTokenError, NotAvailableError, ProblemError } from './client'
import { OPERATOR_ACCESS, watchSession } from './session'

const ClientContext = createContext<ConsoleClient | undefined>(undefined)

/** An answer that will not change on a second ask is not asked for again; a dropped request once. */
export function shouldRetry(failureCount: number, error: unknown): boolean {
  if (error instanceof NotAvailableError || error instanceof ProblemError || error instanceof MissingTokenError) return false
  return failureCount < 1
}

const caches = new WeakMap<ConsoleClient, QueryClient>()

/** One cache per client: a different client never reads another's answers. */
function queriesFor(client: ConsoleClient): QueryClient {
  let queries = caches.get(client)
  if (!queries) {
    queries = new QueryClient({
      defaultOptions: { queries: { retry: shouldRetry, retryDelay: 300, refetchOnWindowFocus: false } },
    })
    caches.set(client, queries)
  }
  return queries
}

export function ClientProvider({ client, children }: { client: ConsoleClient; children: ReactNode }) {
  const queries = useMemo(() => queriesFor(client), [client])
  useEffect(() => watchSession(() => { void queries.resetQueries({ queryKey: OPERATOR_ACCESS, exact: true }) }), [queries])
  return (
    <ClientContext.Provider value={client}>
      <QueryClientProvider client={queries}>{children}</QueryClientProvider>
    </ClientContext.Provider>
  )
}

export function useClient(): ConsoleClient {
  const client = useContext(ClientContext)
  if (!client) throw new Error('useClient needs a ClientProvider')
  return client
}
