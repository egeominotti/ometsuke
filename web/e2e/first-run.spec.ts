import { expect, test } from './binary.ts'

test.use({ replay: { firstRun: true, live: true } })

test('a refused socket can be corrected and connected from first run', async ({ page, console, guard }) => {
  await page.goto(console.link())
  await expect(page.getByRole('heading', { name: 'No kernel to watch yet' })).toBeVisible()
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
