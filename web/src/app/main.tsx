import { createRoot } from 'react-dom/client'
import type { RouteObject } from 'react-router'
import type { ConsoleClient } from '@/api/client'
import { createHttpClient } from '@/api/http/client'
import '@/theme/app.css'
import { App } from './App'

/** The production client, or in the fixtures build a client with no network and the shell's boards. */
async function start(): Promise<{ client: ConsoleClient; extra: RouteObject[] }> {
  if (import.meta.env.MODE === 'fixtures') {
    const [{ createFixtureClient }, { boardRoutes }] = await Promise.all([import('@/fixtures/client'), import('./boards')])
    return { client: createFixtureClient(), extra: boardRoutes }
  }
  return { client: createHttpClient(), extra: [] }
}

const root = document.getElementById('root')
if (root === null) throw new Error('index.html has no #root')

const { client, extra } = await start()
createRoot(root).render(<App client={client} extra={extra} />)
