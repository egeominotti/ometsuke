import type { ReactNode } from 'react'
import { BrowserRouter, type RouteObject } from 'react-router'
import type { ConsoleClient } from '@/api/client'
import { ClientProvider } from '@/api/provider'
import { NotYetProvider } from '@/components/NotYet'
import { RootBoundary } from './boundaries'
import { DemoNotice } from './DemoNotice'
import { INSTALL_HREF, isPublicDemo, routerBase } from './demo'
import { type LinkRefusals, LinkRefused } from './LinkRefused'
import { HelpSelectionProvider } from '@/features/assistant/helpSelection'
import { AppRoutes } from './routes'
import { ThemeProvider } from './theme/ThemeProvider'

/** Everything a screen reads from its context: the client, the theme and the "not available yet" announcer. */
export function Providers({ client, children }: { client: ConsoleClient; children: ReactNode }) {
  return (
    <ClientProvider client={client}>
      <ThemeProvider>
        <NotYetProvider><HelpSelectionProvider>{children}</HelpSelectionProvider></NotYetProvider>
      </ThemeProvider>
    </ClientProvider>
  )
}

export function App({ client, extra, refusals }: { client: ConsoleClient; extra?: RouteObject[]; refusals?: LinkRefusals }) {
  return (
    <RootBoundary>
      <Providers client={client}>
        {isPublicDemo() && <DemoNotice installHref={INSTALL_HREF} />}
        <BrowserRouter basename={routerBase()}>
          <AppRoutes extra={extra} />
        </BrowserRouter>
        {refusals !== undefined && <LinkRefused refusals={refusals} />}
      </Providers>
    </RootBoundary>
  )
}
