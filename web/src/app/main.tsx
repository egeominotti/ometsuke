import { createRoot } from 'react-dom/client'
import type { RouteObject } from 'react-router'
import type { ConsoleClient } from '@/api/client'
import { watchToken } from '@/api/http/api'
import { createHttpClient } from '@/api/http/client'
import '@/theme/app.css'
import { App } from './App'

/** The production client, or in the fixtures build a client with no network and the shell's boards. */
async function start(): Promise<{ client: ConsoleClient; extra: RouteObject[] }> {
  if (import.meta.env.MODE === 'fixtures') {
    const [{ createFixtureClient }, { boardRoutes }] = await Promise.all([import('@/fixtures/client'), import('./boards')])
    return { client: createFixtureClient(), extra: boardRoutes }
  }
  // Before the router reads the address: the link's fragment holds the token, and leaves the address
  // here; a link opened later on this tab only changes the fragment.
  watchToken()
  return { client: createHttpClient(), extra: [] }
}

const root = document.getElementById('root')
if (root === null) throw new Error('index.html has no #root')

const { client, extra } = await start()
createRoot(root).render(<App client={client} extra={extra} />)
