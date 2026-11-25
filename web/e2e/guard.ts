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
  /** Fails the test on anything recorded and not allowed. */
  check(): void
}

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
  // Chromium writes every answer of 400 or more to the console. In this API a 503 is only ever
  // `not_configured` (contract section 1): a state the page draws, not an error, so it passes.
  const allowed: RegExp[] = [/^Failed to load resource: the server responded with a status of 503 \(Service Unavailable\) \(http:\/\/127\.0\.0\.1:\d+\/api\/v1\//]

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
    check() {
      expect(violations, 'Content-Security-Policy violations').toEqual([])
      expect(foreign, 'requests to another origin').toEqual([])
      expect(
        errors.filter((e) => !allowed.some((p) => p.test(e))),
        'console errors',
      ).toEqual([])
    },
  }
}
