/* The gate against known wrong screens: each mutation of a rendered reference below passed the first
   gate (0.1% of pixels at threshold 0.1; task 5 review, findings 1 and 2). Each must now fail on its
   pixels, and an exact re-render must pass. */
import { expect, test, type Page } from '@playwright/test'
import { captureMockup, open, prepare, snapshot } from './capture.ts'
import { judge } from './gate.ts'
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

/** The kinds of problem the gate finds once the mutation is applied to the reference: `pixels`, `size`, … */
async function mutated(page: Page, name: string, theme: Theme, body: string): Promise<string[]> {
  await prepare(page, name, theme)
  const expected = await captureMockup(page, name, theme)
  await open(page, mockupPath(name, theme))
  await page.evaluate(`(() => { ${PRELUDE}\n${body} })()`)
  return judge(expected, await snapshot(page), []).problems.map((p) => p.slice(0, p.indexOf(':')))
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
