import type { Page } from '@playwright/test'
import { expect, test } from './binary.ts'
import { replayed } from './screens.ts'

test.use({ replay: { firstRun: true, live: true } })

test('a refused socket can be corrected and connected from first run', async ({ page, console, guard }) => {
  await page.goto(console.link())
  await expect(page.getByRole('heading', { name: 'Connect to Tetragon' })).toBeVisible()
  const socket = page.getByRole('textbox', { name: 'Tetragon socket' })
  const connect = page.getByRole('button', { name: 'Connect' })
  await socket.fill('relative.sock')
  guard.allow(/status of 400 .*\/api\/v1\/agent\/connect\)$/)
  await connect.click()
  await expect(page.getByRole('alert')).toContainText('Not a Tetragon socket')
  await expect(socket).toHaveAccessibleDescription(/Give unix:\/\//)
  if (console.socket === undefined) throw new Error('missing fake Tetragon socket')
  await socket.fill(console.socket)
  await connect.click()
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Overview', { timeout: 10_000 })
  await expect(page.getByRole('banner')).toContainText('1.8.0 connected')
})

async function holdStream(page: Page) {
  let release: () => void = () => undefined
  const gate = new Promise<void>((resolve) => { release = resolve })
  await page.route('**/api/v1/stream', async (route) => {
    await gate
    await route.continue()
  })
  return release
}

async function connect(page: Page, socket: string | undefined) {
  if (socket === undefined) throw new Error('missing fake Tetragon socket')
  await page.getByLabel('Tetragon socket').fill(socket)
  await page.getByRole('button', { name: 'Connect' }).click()
}

test('first run opens Overview when ingestion finishes before the live stream connects', async ({ page, console }) => {
  const release = await holdStream(page)
  try {
    await page.goto(console.link())
    await expect(page.getByRole('heading', { name: 'Connect to Tetragon' })).toBeVisible()
    await connect(page, console.socket)
    await replayed(page, 53)
  } finally {
    release()
  }
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Overview', { timeout: 5_000 })
})

test('an empty tree finds a container recorded before its stream connects', async ({ page, console }) => {
  const release = await holdStream(page)
  try {
    await page.goto('/tree')
    await expect(page.getByText('No container has run anything yet.')).toBeVisible()
    const operator = await page.context().newPage()
    await operator.goto(console.link())
    await connect(operator, console.socket)
    await replayed(page, 53)
  } finally {
    release()
  }
  await expect(page).toHaveURL(/\/tree\/.+/, { timeout: 5_000 })
  await expect(page.getByRole('treegrid', { name: 'Process lineage' })).toBeVisible()
})

test('the tree catches up when the first container snapshot is delivered after a burst', async ({ page, console }) => {
  let release: () => void = () => undefined
  const gate = new Promise<void>((resolve) => { release = resolve })
  let emptyReads = 0
  await page.route('**/api/v1/containers', async (route) => {
    const response = await route.fetch()
    const body = await response.json() as { containers: unknown[] }
    if (body.containers.length === 0) {
      emptyReads++
      await gate
    }
    await route.fulfill({ response })
  })
  const network = await page.context().newCDPSession(page)
  await network.send('Network.enable')
  let delivered = 0
  network.on('Network.eventSourceMessageReceived', (event) => {
    if (event.eventName === 'entry') delivered++
  })
  try {
    const subscribed = page.waitForResponse((response) => new URL(response.url()).pathname === '/api/v1/stream')
    await page.goto('/tree')
    await subscribed
    await expect.poll(() => emptyReads).toBeGreaterThan(0)
    const operator = await page.context().newPage()
    await operator.goto(console.link())
    await connect(operator, console.socket)
    await expect.poll(() => delivered).toBe(53)
  } finally {
    release()
  }
  await expect(page.getByRole('treegrid', { name: 'Process lineage' })).toBeVisible({ timeout: 5_000 })
})
