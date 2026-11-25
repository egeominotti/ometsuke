/* What a page must never do, watched from outside on every test: write an error to the console,
   throw, break the Content-Security-Policy, or ask another origin for anything. Violations of the
   policy are caught twice: by a `securitypolicyviolation` listener installed before the page's own
   scripts, and by the console message Chromium writes for each. */
import { expect, type Page } from '@playwright/test'

export interface Guard {
  /** Lets console errors matching `pattern` pass, for a test that provokes one on purpose. */
  allow(pattern: RegExp): void
  /** The CSP violations seen so far, as `directive blocked-uri at source`, and forgets them. */
  take(): string[]
  /** Fails the test on anything recorded and not allowed, once the answers it is reading are read. */
  check(): Promise<void>
}

/** What Chromium writes for an answer of 400 or more; the URL is the message's location. */
const FAILED_LOAD = /^Failed to load resource: the server responded with a status of 503 \(Service Unavailable\) \((.+)\)$/

const REPORT = '__ometsukeViolation'

function listen(name: string): void {
  document.addEventListener('securitypolicyviolation', (event) => {
    const report = (window as unknown as Record<string, (text: string) => void>)[name]
    report?.(`${event.effectiveDirective} ${event.blockedURI || '(inline)'} at ${event.sourceFile}:${String(event.lineNumber)}`)
  })
}

export async function guardPage(page: Page, origin: string): Promise<Guard> {
  const errors: string[] = []
  const violations: string[] = []
  const foreign: string[] = []
  const allowed: RegExp[] = []
  // Chromium writes every answer of 400 or more to the console. A GET of the API answered 503 with a
  // problem whose code is `not_configured` is a state the page draws (contract section 2), not an
  // error: its console line passes. Any other 503 fails the test unless the test allows it.
  const notConfigured = new Set<string>()
  const reading: Promise<void>[] = []
  page.on('response', (response) => {
    const request = response.request()
    if (response.status() !== 503 || request.method() !== 'GET' || !response.url().startsWith(`${origin}/api/v1/`)) return
    reading.push(
      response
        .json()
        .then((body: unknown) => {
          if ((body as { code?: unknown } | null)?.code === 'not_configured') notConfigured.add(response.url())
        })
        .catch(() => undefined),
    )
  })
  const isNotConfigured = (error: string) => {
    const url = FAILED_LOAD.exec(error)?.[1]
    return url !== undefined && notConfigured.has(url)
  }

  await page.exposeFunction(REPORT, (text: string) => violations.push(text))
  await page.addInitScript(listen, REPORT)
  page.on('console', (message) => {
    if (message.type() === 'error') errors.push(`${message.text()} (${message.location().url})`)
  })
  page.on('pageerror', (error) => errors.push(`uncaught: ${error.message}`))
  page.on('request', (request) => {
    const url = request.url()
    if (!url.startsWith(`${origin}/`)) foreign.push(`${request.method()} ${url}`)
  })

  return {
    allow: (pattern) => allowed.push(pattern),
    take: () => violations.splice(0),
    async check() {
      await Promise.all(reading)
      expect(violations, 'Content-Security-Policy violations').toEqual([])
      expect(foreign, 'requests to another origin').toEqual([])
      expect(
        errors.filter((e) => !isNotConfigured(e) && !allowed.some((p) => p.test(e))),
        'console errors',
      ).toEqual([])
    },
  }
}
