/* The identity check: every screen of `screens` against its mockup, in both themes (gate.ts). */
import { mkdirSync, statSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { expect, test, type TestInfo } from '@playwright/test'
import { approvalCoverage, approvalsFor, loadApprovals } from './approvals.ts'
import { captureMockup, open, openScreen, prepare, snapshot } from './capture.ts'
import { judge, type Capture, type Verdict } from './gate.ts'
import { mockupPath, serveMockups } from './mockup/serve.ts'
import { screens } from './screens.ts'
import { THEMES, boardFile, canvasSize, mockupNames, nameOf } from './sources.ts'

const approvals = loadApprovals()

/** Writes the evidence into the test's output folder, which CI keeps, and attaches it to the report. */
async function attach(info: TestInfo, expected: Capture, actual: Capture, verdict: Verdict): Promise<void> {
  const lines = [...verdict.missing.map((l) => `- ${l}`), ...verdict.extra.map((l) => `+ ${l}`)].join('\n') || '(none)'
  const files: [string, Buffer | string, string][] = [
    ['expected.png', expected.png, 'image/png'],
    ['actual.png', actual.png, 'image/png'],
    ['diff.png', verdict.diff, 'image/png'],
    ['differing-lines.txt', `${lines}\n`, 'text/plain'],
  ]
  for (const [name, body, contentType] of files) {
    const path = info.outputPath(name)
    writeFileSync(path, body)
    await info.attach(name, { path, contentType })
  }
}

for (const screen of screens) {
  for (const theme of THEMES) {
    test(`${screen.mockup} in the ${theme} theme`, async ({ page }, info) => {
      const name = nameOf(screen.mockup)
      await prepare(page, name, theme)
      const expected = await captureMockup(page, name, theme, screen.props)
      await openScreen(page, screen)
      const actual = await snapshot(page)
      const verdict = judge(expected, actual, approvalsFor(approvals, screen.mockup, theme))
      await attach(info, expected, actual, verdict)
      // The reference dataset is English. This also catches an old label copied into both views.
      expect(actual.lines.join('\n')).not.toMatch(/[\p{Script=Han}\p{Script=Hiragana}\p{Script=Katakana}]/u)
      expect(verdict.problems).toEqual([])
    })
  }
}

const mockups = mockupNames().map((n) => boardFile(n, 'dark'))
const coverage = approvalCoverage(
  approvals,
  mockups,
  screens.map((s) => s.mockup),
)

test('every approval names a mockup', () => {
  expect(coverage.unknown).toEqual([])
})

// An approval for a screen without a row cannot be checked yet: it is listed as pending, not ignored.
for (const a of coverage.pending) {
  test.skip(`pending approval, ${a.screen} has no row in screens yet: ${a.expected ?? JSON.stringify(a.region)}`, () => {})
}

test('a mockup equals itself', async ({ page }) => {
  await prepare(page, 'Main', 'dark')
  const first = await captureMockup(page, 'Main', 'dark')
  const second = await captureMockup(page, 'Main', 'dark')
  expect(judge(first, second, []).problems).toEqual([])
  expect(first.lines).toEqual(expect.arrayContaining(['Overview', 'lab-vm-01', 'Cases awaiting review']))
  // The reference is drawn with the build's own font files, not with fallbacks.
  const loaded = await page.evaluate(() => [...document.fonts].filter((f) => f.status === 'loaded').map((f) => f.family))
  expect(new Set(loaded.map((f) => f.replace(/"/g, '')))).toEqual(new Set(['IBM Plex Sans', 'IBM Plex Mono', 'Jost']))
})

test('a different screen is caught', async ({ page }) => {
  await prepare(page, 'Main', 'dark')
  const main = await captureMockup(page, 'Main', 'dark')
  const events = await captureMockup(page, 'Events', 'dark')
  const problems = judge(main, events, []).problems.map((p) => p.split(':')[0])
  expect(problems).toEqual(expect.arrayContaining(['size', 'pixels', 'text']))
})

test('contact sheet', async ({ page }, info) => {
  test.setTimeout(180_000)
  const dir = join(info.project.outputDir, 'mockups')
  mkdirSync(dir, { recursive: true })
  await serveMockups(page)
  const written: string[] = []
  for (const name of mockupNames()) {
    for (const theme of THEMES) {
      await page.setViewportSize(canvasSize(boardFile(name, theme)))
      await page.emulateMedia({ colorScheme: theme })
      await open(page, mockupPath(name, theme))
      const path = join(dir, `${name}-${theme}.png`)
      // The whole page: some boards overflow their canvas size (the top bar's rule, Main's last row).
      await page.screenshot({ path, fullPage: true, animations: 'disabled', caret: 'hide' })
      written.push(path)
    }
  }
  expect(written.filter((path) => statSync(path).size > 0)).toHaveLength(screens.length * THEMES.length)
})
