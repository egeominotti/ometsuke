/* The gate against known wrong screens: each mutation of a rendered reference below passed the first
   gate (0.1% of pixels at threshold 0.1; task 5 review, findings 1 and 2). Each must now fail on its
   pixels, and an exact re-render must pass. */
import { expect, test, type Page } from '@playwright/test'
import { PNG } from 'pngjs'
import { captureMockup, open, prepare, snapshot } from './capture.ts'
import { judge, type Capture } from './gate.ts'
import { mockupPath } from './mockup/serve.ts'
import { THEMES, type Theme } from './sources.ts'

test.describe.configure({ mode: 'parallel' })

/** Helpers for the mutations; each throws when its target is missing, so no mutation is a no-op. */
const PRELUDE = `
  const all = (selector) => {
    const found = [...document.querySelectorAll(selector)]
    if (found.length === 0) throw new Error('nothing matches ' + selector)
    return found
  }
  const one = (selector) => all(selector)[0]
  const byText = (selector, text) => {
    const found = all(selector).find((el) => el.textContent === text)
    if (found === undefined) throw new Error('no ' + selector + ' reads ' + text)
    return found
  }
  const colourOf = (selector) => getComputedStyle(one(selector)).color
  const active = () => {
    const found = all('nav[aria-label="Main"] a').filter((a) => a.style.fontWeight === '600')
    if (found.length !== 1) throw new Error('no single active item')
    return found[0]
  }
  const groupHeads = 'nav[aria-label="Main"] > div > div:first-child'
`

/** Main, both themes. */
const MAIN: [string, string][] = [
  ['every h2 at weight 400', `all('h2').forEach((h) => { h.style.fontWeight = '400' })`],
  ['sidebar group heads with a 12px gap instead of 10px', `all(groupHeads).forEach((e) => { e.style.gap = '12px' })`],
  ['the heading row with a 16px gap instead of 12px', `one('main > div').style.gap = '16px'`],
  ['the h1 in IBM Plex Sans instead of Jost', `one('h1').style.fontFamily = "'IBM Plex Sans'"`],
  ['one h2 at 14px instead of 15px', `byText('h2', 'On your desk').style.fontSize = '14px'`],
  ['sidebar labels at 0.06em letter-spacing instead of 0.08em', `all(groupHeads + ' > span:last-child').forEach((e) => { e.style.letterSpacing = '0.06em' })`],
  ['the axis text in ink instead of ink-muted', `one('section[aria-label="The watch"] > div:nth-of-type(2)').style.color = colourOf('h1')`],
  ['the blue mark of the active item removed', `active().style.boxShadow = 'none'`],
  ['every panel border transparent', `all('section, article').forEach((e) => { e.style.borderColor = 'transparent' })`],
  ['the dot grid removed', `one('main').style.backgroundImage = 'none'`],
  ['the ground of the active item removed', `active().style.background = 'transparent'`],
  ['a panel ground set to the page ground', `one('section[aria-label="The watch"]').style.background = getComputedStyle(document.documentElement).backgroundColor`],
]

/** The reference, the mutated page's capture, and the kinds of problem the gate finds between them. */
async function mutation(page: Page, name: string, theme: Theme, body: string): Promise<{ expected: Capture; actual: Capture; kinds: string[] }> {
  await prepare(page, name, theme)
  const expected = await captureMockup(page, name, theme)
  await open(page, mockupPath(name, theme))
  await page.evaluate(`(() => { ${PRELUDE}\n${body} })()`)
  const actual = await snapshot(page)
  return { expected, actual, kinds: judge(expected, actual, []).problems.map((p) => p.slice(0, p.indexOf(':'))) }
}

/** The kinds of problem the gate finds once the mutation is applied to the reference: `pixels`, `size`, … */
async function mutated(page: Page, name: string, theme: Theme, body: string): Promise<string[]> {
  return (await mutation(page, name, theme, body)).kinds
}

/** Whether two captures hold the same pixels, decoded, whatever their PNG encoding. */
function samePixels(a: Capture, b: Capture): boolean {
  const [x, y] = [PNG.sync.read(a.png), PNG.sync.read(b.png)]
  return x.width === y.width && x.height === y.height && x.data.equals(y.data)
}

for (const theme of THEMES) {
  test(`Main, ${theme}: an exact re-render passes`, async ({ page }) => {
    await prepare(page, 'Main', theme)
    const first = await captureMockup(page, 'Main', theme)
    const second = await captureMockup(page, 'Main', theme)
    expect(judge(first, second, []).problems).toEqual([])
  })

  for (const [label, body] of MAIN) {
    test(`Main, ${theme}: ${label} fails`, async ({ page }) => {
      expect(await mutated(page, 'Main', theme, body)).toContain('pixels')
    })
  }
}

test('Events, light: the bottom rule of the top bar removed fails', async ({ page }) => {
  expect(await mutated(page, 'Events', 'light', `one('header').style.borderBottomColor = 'transparent'`)).toContain('pixels')
})

// React writes `In the last {n} minutes` as three text nodes. Chromium on macOS shapes each node on
// its own, which moves glyphs; Chromium on Linux renders the split text pixel for pixel like the
// joined text (seen on Debian 13, 2026-11-25). Hence the Global Constraint "one text node per mockup
// text node", which costs nothing on Linux and protects macOS.
const SPLIT_AROUND_NUMBERS = `
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT)
  const texts = []
  while (walker.nextNode()) texts.push(walker.currentNode)
  let splits = 0
  for (let node of texts) {
    for (;;) {
      const m = /\\d+/.exec(node.data)
      if (m === null || node.data.trim().length <= m[0].length) break
      const number = m.index > 0 ? node.splitText(m.index) : node
      if (m.index > 0) splits++
      if (number.data.length <= m[0].length) break
      node = number.splitText(m[0].length)
      splits++
    }
  }
  if (splits === 0) throw new Error('nothing was split')`

test('Main, dark: text split into nodes around its numbers fails where it renders differently, and passes once normalised', async ({ page }) => {
  const split = await mutation(page, 'Main', 'dark', SPLIT_AROUND_NUMBERS)
  if (samePixels(split.expected, split.actual)) {
    // Nothing to catch: this platform draws split text exactly like joined text.
    test.info().annotations.push({ type: 'note', description: 'the split render is pixel-identical to the joined one here' })
  } else {
    expect(split.kinds).toContain('pixels')
  }
  expect(await mutated(page, 'Main', 'dark', `${SPLIT_AROUND_NUMBERS}\ndocument.body.normalize()`)).toEqual([])
})

for (const radius of ['0px', '4px']) {
  test(`Main, light: buttons and links with a ${radius} radius instead of 2px fail on their corners`, async ({ page }) => {
    const body = `all('button, a[style*="border-radius"]').forEach((e) => { e.style.borderRadius = '${radius}' })`
    expect(await mutated(page, 'Main', 'light', body)).toContain('corners')
  })
}

test('Main, dark: a page 20px taller fails on its size', async ({ page }) => {
  expect(await mutated(page, 'Main', 'dark', `one('main').style.paddingBottom = '44px'`)).toContain('size')
})

test('Topbar, dark: the bottom rule, which lies below the 48px board, removed fails', async ({ page }) => {
  expect(await mutated(page, 'Topbar', 'dark', `one('header').style.borderBottomColor = 'transparent'`)).toContain('pixels')
})

test('DecisionDetail, light: a seal chip and a filled tag drawn in the ground colour fail on their marks', async ({ page }) => {
  // Pre-flight D2: the glyph of the chip and the text of a filled tag in bg instead of white.
  const body = `
    const ground = getComputedStyle(document.documentElement).backgroundColor
    one('a span[lang="ja"]').style.color = ground
    byText('span', 'Critical').style.color = ground`
  expect(await mutated(page, 'DecisionDetail', 'light', body)).toContain('marks')
})

test('ProcessTree, dark: a well with a select is named by the chosen option alone, not by every option', async ({ page }) => {
  await prepare(page, 'ProcessTree', 'dark')
  const shot = await captureMockup(page, 'ProcessTree', 'dark')
  expect(shot.corners.map((c) => c.text)).toContain('Container checkout-api, 9c41d07be2a1')
  // The page is as it was found: all three options are still there.
  expect(await page.locator('#pt-container option').count()).toBe(3)
})

test('ProcessTree, dark: a well that holds a select with a 4px radius instead of 2px fails on its corners', async ({ page }) => {
  const body = `one('#pt-container').parentElement.style.borderRadius = '4px'`
  expect(await mutated(page, 'ProcessTree', 'dark', body)).toContain('corners')
})

// Final review: these two passed the gate when anti-aliased pixels were left out and up to 8 in a
// cluster could differ. The Pause icon swapped for Resume differs by 17 pixels, mostly anti-aliased;
// the primary action is unbordered, so the corner check never named it.
test('Events, dark: the Pause icon of "Hold the stream" swapped for the Resume icon fails', async ({ page }) => {
  const body = `byText('button', 'Hold the stream').querySelector('svg path').setAttribute('d', 'M7 5l12 7-12 7z')`
  expect(await mutated(page, 'Events', 'dark', body)).toContain('pixels')
})

for (const theme of THEMES) {
  test(`Main, ${theme}: the primary action with a 4px radius instead of 2px fails`, async ({ page }) => {
    const body = `byText('a', 'Read the case').style.borderRadius = '4px'`
    expect((await mutated(page, 'Main', theme, body)).length).toBeGreaterThan(0)
  })
}
