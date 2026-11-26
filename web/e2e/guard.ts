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

/** Chromium also reports a 503 on the console, with the request URL as its location. */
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
  // Judge every 503 response directly. Chromium's console line only identifies the URL,
  // so two requests to the same URL can have the same line and different outcomes.
  const responses = new Map<string, number>()
  const reading: Promise<string | undefined>[] = []
  page.on('response', (response) => {
    if (response.status() !== 503) return
    const url = response.url()
    const method = response.request().method()
    const error = `${method} ${url} answered 503 (Service Unavailable)`
    responses.set(url, (responses.get(url) ?? 0) + 1)
    if (method !== 'GET' || !url.startsWith(`${origin}/api/v1/`)) {
      reading.push(Promise.resolve(error))
      return
    }
    reading.push(
      response
        .json()
        .then((body: unknown) => ((body as { code?: unknown } | null)?.code === 'not_configured' ? undefined : error))
        .catch(() => error),
    )
  })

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
      const responsesWithErrors = (await Promise.all(reading)).filter((error) => error !== undefined)
      const duplicates = new Map(responses)
      const consoleErrors = errors.filter((error) => {
        const url = FAILED_LOAD.exec(error)?.[1]
        if (url === undefined) return true
        const count = duplicates.get(url) ?? 0
        if (count === 0) return true
        duplicates.set(url, count - 1)
        return false
      })
      expect(violations, 'Content-Security-Policy violations').toEqual([])
      expect(foreign, 'requests to another origin').toEqual([])
      expect(
        [...consoleErrors, ...responsesWithErrors].filter((e) => !allowed.some((p) => p.test(e))),
        'console errors and unexpected 503 responses',
      ).toEqual([])
    },
  }
}
