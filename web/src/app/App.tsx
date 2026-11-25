import type { ReactNode } from 'react'
import { BrowserRouter, type RouteObject } from 'react-router'
import type { ConsoleClient } from '@/api/client'
import { ClientProvider } from '@/api/provider'
import { NotYetProvider } from '@/components/NotYet'
import { RootBoundary } from './boundaries'
import { AppRoutes } from './routes'
import { ThemeProvider } from './theme/ThemeProvider'

/** Everything a screen reads from its context: the client, the theme and the "not available yet" announcer. */
export function Providers({ client, children }: { client: ConsoleClient; children: ReactNode }) {
  return (
    <ClientProvider client={client}>
      <ThemeProvider>
        <NotYetProvider>{children}</NotYetProvider>
      </ThemeProvider>
    </ClientProvider>
  )
}

export function App({ client, extra }: { client: ConsoleClient; extra?: RouteObject[] }) {
  return (
    <RootBoundary>
      <Providers client={client}>
        <BrowserRouter>
          <AppRoutes extra={extra} />
        </BrowserRouter>
      </Providers>
    </RootBoundary>
  )
}
