import { createRoot } from 'react-dom/client'
import type { RouteObject } from 'react-router'
import type { ConsoleClient } from '@/api/client'
import { watchToken } from '@/api/http/api'
import { createHttpClient } from '@/api/http/client'
import '@/theme/app.css'
import { App } from './App'
import { isPublicDemo, routerBase } from './demo'
import { createLinkRefusals, type LinkRefusals } from './LinkRefused'

/** The production client, or in the fixtures build a client with no network and the shell's boards. */
async function start(): Promise<{ client: ConsoleClient; extra: RouteObject[]; refusals?: LinkRefusals }> {
  if (import.meta.env.MODE === 'fixtures') {
    const [{ createFixtureClient }, { boardRoutes }] = await Promise.all([import('@/fixtures/client'), import('./boards')])
    // The public demo is served without an API: answer its requests in the page, send nothing.
    if (isPublicDemo()) (await import('./demoFetch')).installDemoGuards(window)
    const path = location.pathname.slice((routerBase() ?? '').length) || '/'
    const reviewExecutable = path === '/protection/autonomous' && new URLSearchParams(location.search).get('board') === 'review'
    // The public demo is the console alone: the identity boards are for the visual gate.
    return { client: createFixtureClient({ reviewExecutable }), extra: isPublicDemo() ? [] : boardRoutes }
  }
  // Before the router reads the address: the link's fragment holds the token, and leaves the address
  // here; a link opened later on this tab only changes the fragment. A token the API refuses is not
  // kept, and the page says so.
  const refusals = createLinkRefusals()
  watchToken(window, refusals.raise)
  return { client: createHttpClient(), extra: [], refusals }
}

const root = document.getElementById('root')
if (root === null) throw new Error('index.html has no #root')

const { client, extra, refusals } = await start()
createRoot(root).render(<App client={client} extra={extra} refusals={refusals} />)
