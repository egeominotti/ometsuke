// The console's screens a static host can serve as files: every literal route
// path in web/src/app/routes.tsx, optional parameters dropped; no root, required
// parameters or catch-all.
// GitHub Pages has no rewrites, so the demo build copies its index.html to each.

export function staticRoutes(routesSource: string): string[] {
  const out = new Set<string>()
  for (const [, raw] of routesSource.matchAll(/path: '(\/[^']*)'/g)) {
    const path = raw.replace(/\/:[^/]+\?$/, '')
    if (path === '/' || path.includes(':') || path.includes('*')) continue
    out.add(path.slice(1))
  }
  return [...out]
}
