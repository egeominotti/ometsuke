/* The identity check (plan Decision 8): every screen of `screens` against its mockup, in both themes. */
import { mkdirSync, statSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { expect, test, type Page, type TestInfo } from '@playwright/test'
import { approvalsFor, loadApprovals, settleText, type Approval, type Theme } from './approvals.ts'
import { MAX_DIFF_RATIO, comparePng, regionDiffers, type Region } from './compare.ts'
import { canvasSize, mockupNames } from './mockup/render.ts'
import { mockupPath, serveMockups } from './mockup/serve.ts'
import { screens } from './screens.ts'
import { diffLines, visibleText, type TextDiff } from './text.ts'

const THEMES: readonly Theme[] = ['dark', 'light']
const approvals = loadApprovals()

/** A seal or a filled capital tag as drawn. */
interface Mark {
  text: string
  color: string
  background: string
  border: string
}

interface Capture {
  png: Buffer
  lines: string[]
  marks: Mark[]
}

const nameOf = (mockup: string): string => mockup.replace(/\.dc\.html$/, '')
const boardOf = (name: string, theme: Theme): string => `${name}${theme === 'light' ? 'Light' : ''}.dc.html`

async function prepare(page: Page, board: string, theme: Theme): Promise<void> {
  await page.setViewportSize(canvasSize(board))
  await page.emulateMedia({ colorScheme: theme })
  await serveMockups(page)
}

/** Opens a page and waits for its fonts and, for the interface, until it has rendered and nothing is busy. */
async function open(page: Page, path: string, app: boolean): Promise<void> {
  const response = await page.goto(path)
  expect(response?.ok(), `${path} answered ${String(response?.status())}`).toBe(true)
  if (app) {
    await page.waitForFunction(
      () => document.querySelector('#root > *') !== null && document.querySelector('[aria-busy="true"]') === null,
    )
  }
  await page.evaluate(async () => {
    await document.fonts.ready
  })
}

/**
 * The seals (`lang="ja"`) and the filled tags (own text in capitals on a ground of their own) of a
 * page, in order, with their computed colours. A wrong colour on a seal chip or a filled tag stays
 * under the pixel limit (pre-flight D2), so these are compared on their own.
 */
async function marks(page: Page): Promise<Mark[]> {
  return page.evaluate(() =>
    [...document.body.querySelectorAll('*')].flatMap((el) => {
      if (!(el instanceof HTMLElement) || !el.checkVisibility()) return []
      const s = getComputedStyle(el)
      const ownText = [...el.childNodes].some((n) => n.nodeType === Node.TEXT_NODE && n.textContent?.trim())
      const filledTag = ownText && s.textTransform === 'uppercase' && s.backgroundColor !== 'rgba(0, 0, 0, 0)'
      if (el.getAttribute('lang') !== 'ja' && !filledTag) return []
      const text = el.innerText.replace(/\s+/g, ' ').trim().toUpperCase()
      return [{ text, color: s.color, background: s.backgroundColor, border: s.borderTopColor }]
    }),
  )
}

async function capture(page: Page, path: string, app = false): Promise<Capture> {
  await open(page, path, app)
  const png = await page.screenshot({ animations: 'disabled', caret: 'hide' })
  return { png, lines: await visibleText(page), marks: await marks(page) }
}

/** Writes the evidence into the test's output folder, which CI keeps, and attaches it to the report. */
async function attach(info: TestInfo, expected: Capture, actual: Capture, diff: Buffer, text: TextDiff): Promise<void> {
  const lines = [...text.missing.map((l) => `- ${l}`), ...text.extra.map((l) => `+ ${l}`)].join('\n') || '(none)'
  const files: [string, Buffer | string, string][] = [
    ['expected.png', expected.png, 'image/png'],
    ['actual.png', actual.png, 'image/png'],
    ['diff.png', diff, 'image/png'],
    ['differing-lines.txt', `${lines}\n`, 'text/plain'],
  ]
  for (const [name, body, contentType] of files) {
    const path = info.outputPath(name)
    writeFileSync(path, body)
    await info.attach(name, { path, contentType })
  }
}

const hasRegion = (a: Approval): a is Approval & { region: Region } => a.region !== undefined

for (const screen of screens) {
  for (const theme of THEMES) {
    test(`${screen.mockup} in the ${theme} theme`, async ({ page }, info) => {
      const name = nameOf(screen.mockup)
      await prepare(page, boardOf(name, theme), theme)
      const expected = await capture(page, mockupPath(name, theme, screen.props))
      const actual = await capture(page, screen.path, true)

      const mine = approvalsFor(approvals, screen.mockup, theme)
      const regions = mine.filter(hasRegion)
      const { ratio, diff } = comparePng(expected.png, actual.png, regions.map((a) => a.region))
      const text = settleText(diffLines(expected.lines, actual.lines), mine)
      const stale = [...text.stale, ...regions.filter((a) => !regionDiffers(expected.png, actual.png, a.region))]
      await attach(info, expected, actual, diff, text)

      expect.soft(stale, 'remove the stale approval').toEqual([])
      expect.soft(ratio, `share of differing pixels, at most ${String(MAX_DIFF_RATIO)}`).toBeLessThanOrEqual(MAX_DIFF_RATIO)
      expect.soft({ missing: text.missing, extra: text.extra }, 'visible text').toEqual({ missing: [], extra: [] })
      expect.soft(actual.marks, 'colours of the seals and the filled tags').toEqual(expected.marks)
    })
  }
}

test('a mockup equals itself', async ({ page }) => {
  await prepare(page, 'Main.dc.html', 'dark')
  const first = await capture(page, mockupPath('Main', 'dark'))
  const second = await capture(page, mockupPath('Main', 'dark'))
  expect(comparePng(first.png, second.png, []).ratio).toBe(0)
  expect(diffLines(first.lines, second.lines)).toEqual({ missing: [], extra: [] })
  expect(first.lines).toEqual(expect.arrayContaining(['Overview', 'lab-vm-01', 'On your desk']))
  expect(second.marks).toEqual(first.marks)
  // The reference is drawn with the build's own font files, not with fallbacks.
  const loaded = await page.evaluate(() => [...document.fonts].filter((f) => f.status === 'loaded').map((f) => f.family))
  expect(new Set(loaded.map((f) => f.replace(/"/g, '')))).toEqual(new Set(['IBM Plex Sans', 'IBM Plex Mono', 'Jost', 'Noto Sans JP']))
})

test('a different screen is caught', async ({ page }) => {
  await prepare(page, 'Main.dc.html', 'dark')
  const main = await capture(page, mockupPath('Main', 'dark'))
  const events = await capture(page, mockupPath('Events', 'dark'))
  expect(comparePng(main.png, events.png, []).ratio).toBeGreaterThan(MAX_DIFF_RATIO)
  const text = diffLines(main.lines, events.lines)
  expect(text.missing).toContain('On your desk')
  expect(text.extra.length).toBeGreaterThan(0)
})

test('a wrong seal chip or filled tag colour is caught below the pixel limit', async ({ page }) => {
  await prepare(page, 'DecisionDetailLight.dc.html', 'light')
  const right = await capture(page, mockupPath('DecisionDetail', 'light'))
  // Pre-flight D2: the chip's glyph and a filled tag's text in the ground colour instead of white.
  await page.evaluate(() => {
    const chip = document.querySelector<HTMLElement>('a span[lang="ja"]')
    const tag = [...document.querySelectorAll<HTMLElement>('span')].find((s) => s.textContent === 'Critical')
    if (chip === null || tag === undefined) throw new Error('no chip or no Critical tag')
    chip.style.color = '#f4f4f2'
    tag.style.color = '#f4f4f2'
  })
  const wrong = await page.screenshot({ animations: 'disabled', caret: 'hide' })
  expect(comparePng(right.png, wrong, []).ratio).toBeLessThanOrEqual(MAX_DIFF_RATIO)
  const changed = (await marks(page)).filter((m, i) => JSON.stringify(m) !== JSON.stringify(right.marks[i]))
  expect(changed.map((m) => m.text)).toEqual(['CRITICAL', '可'])
})

test('contact sheet', async ({ page }, info) => {
  test.setTimeout(180_000)
  const dir = join(info.project.outputDir, 'mockups')
  mkdirSync(dir, { recursive: true })
  await serveMockups(page)
  const written: string[] = []
  for (const name of mockupNames()) {
    for (const theme of THEMES) {
      await page.setViewportSize(canvasSize(boardOf(name, theme)))
      await page.emulateMedia({ colorScheme: theme })
      await open(page, mockupPath(name, theme), false)
      const path = join(dir, `${name}-${theme}.png`)
      await page.screenshot({ path, animations: 'disabled', caret: 'hide' })
      written.push(path)
    }
  }
  expect(written.filter((path) => statSync(path).size > 0)).toHaveLength(30)
})
