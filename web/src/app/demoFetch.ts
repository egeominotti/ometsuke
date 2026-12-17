// The public demo runs on a static site: no Ometsuke API is behind it. These
// guards answer every API request inside the page, so nothing is sent.

export const DEMO_API_NOTICE = 'Not part of the public demo: install Ometsuke to see it with live data'
export const DEMO_READ_ONLY = 'The public demo is read-only: install Ometsuke to make changes'

function isApiPath(url: URL, origin: string): boolean {
  return url.origin === origin && (url.pathname.startsWith('/api/') || url.pathname.startsWith('/auth/'))
}

function problem(status: number, title: string): Response {
  return new Response(JSON.stringify({ type: 'about:blank', title, status }), {
    status,
    headers: { 'Content-Type': 'application/problem+json' },
  })
}

/** Wraps fetch so same-origin /api/ and /auth/ requests are answered locally: reads as unavailable, changes as refused. */
export function demoFetch(original: typeof fetch, origin: string): typeof fetch {
  return (input, init) => {
    const href = typeof input === 'string' ? input : input instanceof URL ? input.href : input.url
    if (!isApiPath(new URL(href, origin), origin)) return original(input, init)
    const method = (init?.method ?? (input instanceof Request ? input.method : 'GET')).toUpperCase()
    const read = method === 'GET' || method === 'HEAD'
    return Promise.resolve(read ? problem(404, DEMO_API_NOTICE) : problem(403, DEMO_READ_ONLY))
  }
}

/** Stops links into the API (downloads, sign-in) from navigating away from the demo. */
export function guardApiLinks(doc: Document): void {
  doc.addEventListener(
    'click',
    (event) => {
      const link = event.target instanceof Element ? event.target.closest('a[href]') : null
      if (link instanceof HTMLAnchorElement && isApiPath(new URL(link.href, doc.baseURI), new URL(doc.baseURI).origin)) {
        event.preventDefault()
      }
    },
    true,
  )
}

/** Installs both guards on the page. */
export function installDemoGuards(win: Window): void {
  win.fetch = demoFetch(win.fetch.bind(win), win.location.origin)
  guardApiLinks(win.document)
}
