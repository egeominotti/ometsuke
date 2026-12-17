import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, test } from 'bun:test'
import { staticRoutes } from './demo-routes.ts'

describe('staticRoutes', () => {
  test('keeps the console paths a static host can serve: optional parameters dropped; no root, required parameters or catch-all', () => {
    const source = `
      { path: '/', element: <Overview /> },
      { path: '/events', element: titled('Events', <EventsPage />) },
      { path: '/tree/:container?', element: <TreePage /> },
      { path: '/graphs/catalog', element: <CatalogGraphsPage /> },
      { path: '/policies/:name', element: <PolicyDetail /> },
      { path: '/events', element: <Again /> },
      { path: '*', element: <NotFound /> },`
    expect(staticRoutes(source)).toEqual(['events', 'tree', 'graphs/catalog'])
  })

  test('finds the screens of the real console', () => {
    const routes = staticRoutes(readFileSync(join(import.meta.dirname, '../../web/src/app/routes.tsx'), 'utf8'))
    expect(routes).toContain('events')
    expect(routes).toContain('nodes')
    expect(routes).toContain('protection/egress/live')
    expect(routes).toContain('memory')
    expect(routes.some((r) => r.includes(':') || r.includes('*'))).toBe(false)
  })
})
