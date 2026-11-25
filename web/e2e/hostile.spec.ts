/* A recording whose command line is an attack on the console itself: markup with a script, a
   newline, a right-to-left override, a zero-width space in the binary's path, and 4,000 letters;
   its node and its container are named with markup and controls too. Every view shows them as
   escaped text; nothing in them runs, and nothing grows the page sideways. */
import { readFileSync } from 'node:fs'
import type { Page } from '@playwright/test'
import { expect, test } from './binary.ts'
import { CHECKOUT, RECORDINGS } from './paths.ts'
import { CHECKOUT_CONTAINER, definitions, fitsSideways, KWORKERD_EXEC, ledgerRows, open, replayed, selectedEntry, selectedProcess } from './screens.ts'

const MARKUP = '"><img src=x onerror=window.__pwned=1><script>window.__pwned=1</script>'
const LETTERS = 'x'.repeat(4000)
const ARGUMENTS = `${MARKUP}\n‮txt.exe ${LETTERS}`
const BINARY = '/tmp/.x/kwork​erd'

/** What the console prints: the controls named, the rest as it came (reference: `printable`). */
const SHOWN_BINARY = '/tmp/.x/kwork⟨U+200B⟩erd'
const SHOWN = `${SHOWN_BINARY} ${MARKUP}\\n⟨U+202E⟩txt.exe ${LETTERS}`

/** The node the event names, and the container's name in the sidecar. */
const NODE = 'lab\u202E-vm<svg onload=window.__pwned=1>\u200B01'
const SHOWN_NODE = 'lab⟨U+202E⟩-vm<svg onload=window.__pwned=1>⟨U+200B⟩01'
const CONTAINER_NAME = 'checkout\u202E-api<svg onload=window.__pwned=1>\u2066x'
const SHOWN_CONTAINER = 'checkout⟨U+202E⟩-api<svg onload=window.__pwned=1>⟨U+2066⟩x'

/** The exec line of kworkerd from the checkout story, with the hostile binary and arguments. */
function hostileLine(): string {
  const line = readFileSync(CHECKOUT, 'utf8')
    .split('\n')
    .find((l) => l.includes('"process_exec"') && l.includes('"binary":"/tmp/.x/kworkerd"'))
  if (line === undefined) throw new Error('the checkout story has no exec of kworkerd')
  const event = JSON.parse(line) as { node_name: string; process_exec: { process: { binary: string; arguments: string } } }
  event.process_exec.process.binary = BINARY
  event.process_exec.process.arguments = ARGUMENTS
  event.node_name = NODE
  return JSON.stringify(event)
}

/** The checkout story's sidecar with the container renamed. */
function hostileContainers(): Record<string, { name: string; image: string }> {
  const sidecar = JSON.parse(readFileSync(`${RECORDINGS}/checkout-attack.jsonl.containers.json`, 'utf8')) as Record<string, { name: string; image: string }>
  const known = sidecar[CHECKOUT_CONTAINER]
  if (known === undefined) throw new Error('the checkout sidecar does not name checkout-api')
  return { ...sidecar, [CHECKOUT_CONTAINER]: { ...known, name: CONTAINER_NAME } }
}

test.use({ replay: { lines: [hostileLine()], containers: hostileContainers() } })

/** Nothing of the markup became an element or ran. */
async function inert(page: Page): Promise<void> {
  const dom = await page.evaluate(() => ({
    pwned: (window as unknown as { __pwned?: unknown }).__pwned,
    images: [...document.images].map((img) => img.getAttribute('src') ?? ''),
    handlers: document.querySelectorAll('[onerror], [onload]').length,
    scripts: [...document.scripts].filter((s) => s.textContent.includes('__pwned')).length,
  }))
  expect(dom.pwned).toBeUndefined()
  expect(dom.images).toHaveLength(1)
  expect(dom.images[0]).toMatch(/^\/assets\/ometsuke-mark-[\w-]+\.svg$/)
  expect(dom.handlers).toBe(0)
  expect(dom.scripts).toBe(0)
  const { scroll, client } = await fitsSideways(page)
  expect(scroll).toBeLessThanOrEqual(client)
}

test.beforeEach(async ({ page }) => {
  await replayed(page, 1)
})

test('hostile recording', async ({ page }) => {
  await open(page, '/events')
  const row = ledgerRows(page).first()
  await expect(ledgerRows(page)).toHaveCount(1)
  const cell = row.getByRole('gridcell').filter({ hasText: '<img src=x' })
  await expect(cell).toHaveText(SHOWN)
  // One line of 32px, cut with an ellipsis.
  expect((await row.boundingBox())?.height).toBe(32)
  expect(
    await cell.evaluate((el) => ({ ellipsis: getComputedStyle(el).textOverflow, cut: el.scrollWidth > el.clientWidth })),
  ).toEqual({ ellipsis: 'ellipsis', cut: true })

  // The well holds the whole text and wraps it.
  const well = selectedEntry(page).getByText('<img src=x', { exact: false }).first()
  await expect(well).toHaveText(SHOWN)
  expect(await well.evaluate((el) => el.scrollWidth <= el.clientWidth)).toBe(true)
  await expect(selectedEntry(page).getByRole('heading', { level: 2 })).toHaveText('A program started')
  await inert(page)
})

test('the copy keeps the command line as it came', async ({ page, context }) => {
  await context.grantPermissions(['clipboard-read', 'clipboard-write'])
  await open(page, '/events')
  await selectedEntry(page).getByRole('button', { name: 'Copy the command line' }).click()
  await expect(selectedEntry(page).getByRole('status').filter({ hasText: 'Copied' })).toHaveCount(1)
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(`${BINARY} ${ARGUMENTS}`)
  await inert(page)
})

test('the overview and the tree show it as text too', async ({ page }) => {
  await open(page, '/')
  const latest = page.getByRole('table', { name: 'Latest entries' }).getByRole('row')
  await expect(latest).toHaveCount(1)
  await expect(latest.getByRole('cell').filter({ hasText: '<img src=x' })).toHaveText(SHOWN)
  await inert(page)

  await open(page, `/tree/${CHECKOUT_CONTAINER}?process=${encodeURIComponent(KWORKERD_EXEC)}`)
  await expect(page.getByRole('treegrid', { name: 'Process lineage' }).getByRole('gridcell').filter({ hasText: '<img src=x' })).toHaveText(SHOWN)
  await expect(selectedProcess(page).getByText('<img src=x').first()).toHaveText(SHOWN)
  await inert(page)
})

test('the node and the container names show as text in the top bar, the ledger, the overview and the tree', async ({ page }) => {
  await open(page, '/events')
  const host = page.getByRole('banner').getByText('Host', { exact: true }).locator('..')
  await expect(host).toHaveText(`Host${SHOWN_NODE}`)
  await expect(definitions(selectedEntry(page))).resolves.toMatchObject({ Container: `${SHOWN_CONTAINER} 9c41d07be2a1` })
  await inert(page)

  await open(page, '/')
  await expect(page.getByRole('table', { name: 'Latest entries' }).getByRole('cell').filter({ hasText: SHOWN_CONTAINER })).toHaveCount(1)
  await inert(page)

  await open(page, `/tree/${CHECKOUT_CONTAINER}?process=${encodeURIComponent(KWORKERD_EXEC)}`)
  const chooser = page.getByRole('combobox')
  await expect(chooser.locator('option:checked')).toHaveText(`${SHOWN_CONTAINER}, 9c41d07be2a1`)
  await inert(page)
})

test('at 1024 the page still does not scroll sideways', async ({ page }) => {
  await page.setViewportSize({ width: 1024, height: 768 })
  for (const path of ['/', '/events', `/tree/${CHECKOUT_CONTAINER}?process=${encodeURIComponent(KWORKERD_EXEC)}`]) {
    await open(page, path)
    await inert(page)
  }
})
