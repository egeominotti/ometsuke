/* Serves the reference pages on the preview origin, so they load the same font files as the
   interface: `/__mockup/<name>?theme=<t>` and `/__mockup/logo/<file>` are answered in the browser
   by Playwright and never reach the preview server. */
import { readFileSync, readdirSync } from 'node:fs'
import { join } from 'node:path'
import type { BrowserContext, Page, Route } from '@playwright/test'
import { BRAND, ROOT, type Theme } from '../sources.ts'
import { LOGOS, LOGO_ROUTE, renderMockup } from './render.ts'

const ASSETS = join(ROOT, 'web/dist-fixtures/assets')
const PAGE = /^\/__mockup\/([A-Za-z][A-Za-z0-9]*)$/

/** The address of a reference page. */
export function mockupPath(name: string, theme: Theme, props?: Record<string, unknown>): string {
  const query = new URLSearchParams({ theme })
  if (props !== undefined) query.set('props', JSON.stringify(props))
  return `/__mockup/${name}?${query.toString()}`
}

/** Every `@font-face` rule of the CSS files of the fixtures build. */
export function fixtureFontFaces(): string {
  const css = readdirSync(ASSETS).filter((f) => f.endsWith('.css'))
  const faces = css.flatMap((f) => readFileSync(join(ASSETS, f), 'utf8').match(/@font-face\s*\{[^}]*\}/g) ?? [])
  if (faces.length === 0) throw new Error(`no @font-face in ${ASSETS}: run bun run build:fixtures`)
  return faces.join('\n')
}

async function answer(route: Route, fontFaces: string): Promise<void> {
  const url = new URL(route.request().url())
  try {
    if (url.pathname.startsWith(LOGO_ROUTE)) {
      const file = url.pathname.slice(LOGO_ROUTE.length)
      if (!LOGOS.includes(file)) throw new Error(`no logo ${file}`)
      await route.fulfill({ contentType: 'image/svg+xml', body: readFileSync(join(BRAND, file)) })
      return
    }
    const name = PAGE.exec(url.pathname)?.[1]
    const theme = url.searchParams.get('theme')
    if (name === undefined || (theme !== 'dark' && theme !== 'light')) {
      throw new Error(`not a reference page: ${url.pathname}${url.search}`)
    }
    const props = url.searchParams.get('props')
    const html = renderMockup(name, {
      theme,
      fontFaces,
      ...(props === null ? {} : { props: JSON.parse(props) as Record<string, unknown> }),
    })
    await route.fulfill({ contentType: 'text/html; charset=utf-8', body: html })
  } catch (error) {
    await route.fulfill({ status: 500, contentType: 'text/plain; charset=utf-8', body: String(error) })
  }
}

/** Answers the reference pages for a page or a whole context. */
export async function serveMockups(target: Page | BrowserContext): Promise<void> {
  const fontFaces = fixtureFontFaces()
  await target.route('**/__mockup/**', (route) => answer(route, fontFaces))
}
