/* What the identity check reads from a page in the browser: the image, the visible text, the
   seals and filled tags, and the size of the document. */
import type { Page } from '@playwright/test'
import { expect } from '@playwright/test'
import type { Capture, Corner, Mark } from './gate.ts'
import { mockupPath, serveMockups } from './mockup/serve.ts'
import { boardFile, canvasSize, type Theme } from './sources.ts'
import type { ScreenCase } from './screens.ts'
import { visibleText } from './text.ts'

/** Sets the board's viewport and colour scheme and answers the reference pages. */
export async function prepare(page: Page, name: string, theme: Theme): Promise<void> {
  await page.setViewportSize(canvasSize(boardFile(name, theme)))
  await page.emulateMedia({ colorScheme: theme })
  await serveMockups(page)
}

/** Opens a page and waits for its fonts and, for the interface, until it has rendered and nothing is busy. */
export async function open(page: Page, path: string, app = false): Promise<void> {
  const response = await page.goto(path)
  expect(response?.ok(), `${path} answered ${String(response?.status())}`).toBe(true)
  if (app) {
    await page.waitForFunction(
      () => document.querySelector('#root > *') !== null && document.querySelector('[aria-busy="true"]') === null,
    )
  }
  await settle(page)
}

/** Open the screen in the same interaction state as its reference board. */
export async function openScreen(page: Page, screen: ScreenCase): Promise<void> {
  await open(page, screen.path, true)
  if (screen.helpOpen) {
    await page.getByRole('button', { name: 'AI help', exact: true }).click()
    const panel = page.getByRole('dialog', { name: 'AI help' })
    await expect(panel.getByRole('button', { name: 'Ask AI' })).toBeVisible()
  }
}

async function settle(page: Page): Promise<void> {
  await page.evaluate(async () => {
    await document.fonts.ready
  })
}

/**
 * The section icons, decision marks and filled tags (own uppercase text on a coloured ground) of a
 * page, in order, with their computed colours. A wrong colour on a seal chip or a filled tag can
 * stay under the pixel limit (pre-flight D2), so these are compared on their own.
 */
export async function marks(page: Page): Promise<Mark[]> {
  return page.evaluate(() =>
    [...document.body.querySelectorAll('*')].flatMap((el) => {
      if (!(el instanceof HTMLElement) || !el.checkVisibility()) return []
      const s = getComputedStyle(el)
      const ownText = [...el.childNodes].some((n) => n.nodeType === Node.TEXT_NODE && n.textContent?.trim())
      const filledTag = ownText && s.textTransform === 'uppercase' && s.backgroundColor !== 'rgba(0, 0, 0, 0)'
      const symbol = el.dataset.mark
      if (symbol === undefined && !filledTag) return []
      const text = el.innerText.replace(/\s+/g, ' ').trim().toUpperCase()
      return [{ ...(symbol === undefined ? {} : { symbol }), text, color: s.color, background: s.backgroundColor, border: s.borderTopColor }]
    }),
  )
}

/**
 * The rounded corners of the bordered elements, in order, each named by its text (or a control's
 * value). Anti-aliasing hides a 2px radius from the pixel pass, so a radius of 0 or 4px would pass it.
 */
export async function corners(page: Page): Promise<Corner[]> {
  return page.evaluate(() =>
    [...document.body.querySelectorAll('*')].flatMap((el) => {
      if (!(el instanceof HTMLElement) || !el.checkVisibility()) return []
      const s = getComputedStyle(el)
      const bordered = ['Top', 'Right', 'Bottom', 'Left'].some(
        (side) => s.getPropertyValue(`border-${side.toLowerCase()}-style`) !== 'none' && parseFloat(s.getPropertyValue(`border-${side.toLowerCase()}-width`)) > 0,
      )
      const radius = [s.borderTopLeftRadius, s.borderTopRightRadius, s.borderBottomRightRadius, s.borderBottomLeftRadius].join(' ')
      if (!bordered || radius === '0px 0px 0px 0px') return []
      if (el instanceof HTMLInputElement || el instanceof HTMLTextAreaElement || el instanceof HTMLSelectElement) {
        return [{ text: el.value.replace(/\s+/g, ' ').trim(), radius }]
      }
      // A select inside is named by its chosen option alone, as the text check reads it: the others
      // are the data's, not the design's (a mockup's second option is "billing-worker", the API's "billing-worker, 4b7e19c03fa2").
      const selects = [...el.querySelectorAll('select')]
      const styles = selects.map((select) => select.getAttribute('style'))
      const stand = selects.map((select) => {
        const span = document.createElement('span')
        span.textContent = select.selectedOptions[0]?.text ?? ''
        select.after(span)
        select.style.setProperty('display', 'none', 'important')
        return span
      })
      try {
        return [{ text: el.innerText.replace(/\s+/g, ' ').trim(), radius }]
      } finally {
        selects.forEach((select, i) => {
          stand[i]?.remove()
          const style = styles[i]
          if (style === null || style === undefined) select.removeAttribute('style')
          else select.setAttribute('style', style)
        })
      }
    }),
  )
}

/** What the page shows now, the whole document and not only the viewport. */
export async function snapshot(page: Page): Promise<Capture> {
  await settle(page)
  const size = await page.evaluate(() => ({
    width: document.documentElement.scrollWidth,
    height: document.documentElement.scrollHeight,
  }))
  const png = await page.screenshot({ fullPage: true, animations: 'disabled', caret: 'hide' })
  return { png, size, lines: await visibleText(page), marks: await marks(page), corners: await corners(page) }
}

export async function capture(page: Page, path: string, app = false): Promise<Capture> {
  await open(page, path, app)
  return snapshot(page)
}

/** The reference of a mockup in a theme, on a page already prepared for it. */
export async function captureMockup(page: Page, name: string, theme: Theme, props?: Record<string, unknown>): Promise<Capture> {
  return capture(page, mockupPath(name, theme, props))
}
