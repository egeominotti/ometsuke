/* What the specs read from the console, by role and text, as an operator or a screen reader would. */
import { expect, type Locator, type Page } from '@playwright/test'

/** The checkout story's entries as the ledger lists them, newest first (testdata/recordings). */
export const CHECKOUT_TIMES = [
  '14:02:11.483Z',
  '14:02:11.482Z',
  '14:02:11.480Z',
  '14:02:11.120Z',
  '14:02:11.010Z',
  '14:02:10.861Z',
  '14:02:10.858Z',
  '14:02:10.855Z',
  '14:00:41.770Z',
  '13:59:12.004Z',
  '13:58:02.330Z',
]

/** The checkout-api container: its ID as the events carry it (31 characters) and its exec IDs. */
export const CHECKOUT_CONTAINER = '9c41d07be2a1f3c5d8e0b7a6c4f2e1d'
export const KWORKERD_EXEC = 'bGFiLXZtLTAxOjk3MTg2MjUwMDAwMDA6NTI3MTQ='

/** Opens `path` and waits until the page has drawn and nothing on it is busy. */
export async function open(page: Page, path: string): Promise<void> {
  const response = await page.goto(path)
  expect(response?.status(), `${path} answered`).toBe(200)
  await settled(page)
}

/** Waits until the console has drawn and no region says it is busy, and the fonts are in. */
export async function settled(page: Page): Promise<void> {
  await page.waitForFunction(
    () => document.querySelector('#root > *') !== null && document.querySelector('[aria-busy="true"]') === null,
  )
  await page.evaluate(async () => {
    await document.fonts.ready
  })
}

export const ledger = (page: Page): Locator => page.getByRole('grid', { name: 'Event ledger' })

/** The ledger's entry rows, without the header row. */
export const ledgerRows = (page: Page): Locator => ledger(page).getByRole('row').filter({ has: page.getByRole('gridcell') })

/** A ledger row by its time, `14:02:11.482Z`. */
export const ledgerRow = (page: Page, time: string): Locator =>
  ledgerRows(page).filter({ has: page.getByRole('gridcell', { name: time, exact: true }) })

/** The time column of the ledger, top to bottom. */
export async function ledgerTimes(page: Page): Promise<string[]> {
  return ledgerRows(page).locator('[role="gridcell"]:first-child').allInnerTexts()
}

export const selectedEntry = (page: Page): Locator => page.getByRole('complementary', { name: 'Selected entry' })

export const selectedProcess = (page: Page): Locator => page.getByRole('complementary', { name: 'Selected process' })

/** The marker of the stream in the Events header: "connecting", "live, 3 a minute", "held, 2 waiting". */
export const liveMarker = (page: Page): Locator =>
  page.getByRole('main').getByText(/^(connecting|reconnecting|live, \d+ a minute|held, \d+ waiting)$/)

export const treeRows = (page: Page): Locator => page.getByRole('treegrid', { name: 'Process lineage' }).getByRole('row')

/** The row of the process tree whose pid is `pid`. */
export const treeRow = (page: Page, pid: number): Locator =>
  treeRows(page).filter({ has: page.getByRole('gridcell', { name: `pid ${String(pid)}`, exact: true }) })

/** How wide the document is and how wide its window: the page scrolls sideways when the first is larger. */
export async function fitsSideways(page: Page): Promise<{ scroll: number; client: number }> {
  return page.evaluate(() => ({
    scroll: document.documentElement.scrollWidth,
    client: document.documentElement.clientWidth,
  }))
}

/** Polls the API until it lists `n` entries: the replay is over. */
export async function replayed(page: Page, n: number): Promise<void> {
  await expect
    .poll(
      async () => {
        const response = await page.request.get('/api/v1/entries?limit=100')
        const body = (await response.json()) as { entries: unknown[] }
        return body.entries.length
      },
      { timeout: 30_000, message: `the API lists ${String(n)} entries` },
    )
    .toBe(n)
}

/** The terms of the first definition list in `scope` and their values as shown, in order. */
export async function definitions(scope: Locator): Promise<Record<string, string>> {
  return scope
    .locator('dl')
    .first()
    .evaluate((dl) =>
      Object.fromEntries(
        [...dl.querySelectorAll('dt')].map((dt) => [dt.textContent, (dt.nextElementSibling as HTMLElement | null)?.innerText.trim() ?? '']),
      ),
    )
}
