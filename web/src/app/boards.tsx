import { type ReactNode, useMemo } from 'react'
import type { RouteObject } from 'react-router'
import type { ConsoleClient } from '@/api/client'
import { ClientProvider, useClient } from '@/api/provider'
import { FirstRunPage } from '@/features/first-run/FirstRunPage'
import { Sidebar } from './shell/Sidebar'
import { Topbar } from './shell/Topbar'
import { Titled } from './Titled'

/** The fixture client with an empty ledger: the first run leaves as soon as the ledger has an entry. */
function EmptyLedger({ children }: { children: ReactNode }) {
  const client = useClient()
  const empty = useMemo<ConsoleClient>(
    () => ({ ...client, ledger: { ...client.ledger, entries: () => Promise.resolve({ entries: [], next: null }) } }),
    [client],
  )
  return <ClientProvider client={empty}>{children}</ClientProvider>
}

/** Screens alone, for the identity check: the two shell components and the first run; the fixtures build only. */
export const boardRoutes: RouteObject[] = [
  { path: '/__board/topbar', element: <Topbar /> },
  { path: '/__board/sidebar', element: <Sidebar active="overview" /> },
  {
    path: '/__board/first-run',
    element: (
      <EmptyLedger>
        <Titled title="First run">
          <FirstRunPage />
        </Titled>
      </EmptyLedger>
    ),
  },
]
