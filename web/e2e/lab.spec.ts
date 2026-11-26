/* The real recording (lab-docker-exec.jsonl, Tetragon v1.8.0 on the lab VM): 53 events, the
   container lab-scenario, kworkerd connecting to 1.1.1.1:443, two shells ending with status 127,
   and images replaced in place by containerd and runc. */
import { expect, test } from './binary.ts'
import { LAB } from './paths.ts'
import { definitions, ledger, ledgerRow, ledgerRows, open, replayed, selectedEntry, selectedProcess, treeRow, treeRows } from './screens.ts'

const FULL_ID = '79468db89ca1f24eedc282e9a74ba93'
const KWORKERD = '/tmp/.x/kworkerd -c "exec 3<>/dev/tcp/1.1.1.1/443 && echo connected; exec 3>&-"'

test.use({ replay: { file: LAB } })

test.beforeEach(async ({ page, replay }) => {
  if (replay.speed === undefined) await replayed(page, 53)
})

test('Events lists the real recording and filters it by kind', async ({ page }) => {
  await open(page, '/events')
  await expect(ledger(page)).toHaveAttribute('aria-rowcount', '54')
  await expect(page.getByText(/^53 of 53 entries in the (last 15 minutes|15 minutes before 12:28 UTC)\.$/)).toBeVisible()
  await expect(ledgerRows(page).first()).toContainText('12:27:59.531Z')

  const kind = page.getByRole('combobox', { name: 'Kind' })
  await kind.selectOption('kprobe')
  await expect(ledgerRows(page)).toHaveCount(2)
  await expect(ledgerRow(page, '12:27:57.309Z')).toContainText(KWORKERD)
  await expect(ledgerRow(page, '12:27:55.892Z')).toContainText('/tmp/.h/hostfetch -sS -o /dev/null -m 5 https://1.1.1.1/')
  await expect(page.getByRole('gridcell', { name: 'critical', exact: true })).toHaveCount(2)

  await kind.selectOption('exit')
  await expect(ledger(page)).toHaveAttribute('aria-rowcount', '25')
  await kind.selectOption('exec')
  await expect(ledger(page)).toHaveAttribute('aria-rowcount', '28')
  // containerd replaced its own image: two execs of pid 17027, the new image on top.
  const containerd = ledgerRows(page).filter({ has: page.getByRole('gridcell', { name: '17027', exact: true }) })
  await containerd.first().scrollIntoViewIfNeeded()
  await expect(containerd).toHaveCount(2)
  await expect(containerd.nth(0)).toContainText('/usr/bin/containerd')
  await expect(containerd.nth(1)).toContainText('/proc/self/fd/16 --deserialize 54')
})

test('the connection out of the container shows in full', async ({ page }) => {
  await open(page, '/events?kind=kprobe')
  await ledgerRow(page, '12:27:57.309Z').click()
  const aside = selectedEntry(page)
  await expect(aside.getByText('12:27:57.309Z, kprobe on tcp_connect', { exact: true })).toBeVisible()
  await expect(aside.getByText(KWORKERD, { exact: true })).toBeVisible()
  await expect
    .poll(() => definitions(aside))
    .toEqual({
      PID: '21476',
      'Exec ID': expect.stringMatching(/^…[\w+/=]{8}$/) as unknown as string,
      Parent: '/bin/sh, pid 21466',
      User: 'uid 0',
      'Working directory': '/',
      'Exit status': '0',
      Container: 'lab-scenario 79468db89ca1',
      Image: 'debian:trixie-slim',
      Lineage: "Does not descend from the container's first process",
      Destination: 'tcp 172.17.0.2:32950 -> 1.1.1.1:443',
      Policy: 'tmp-binary-connect',
      'What the kernel did': 'Recorded it',
    })
  // The host's own connection: no container, so no lineage.
  await ledgerRow(page, '12:27:55.892Z').click()
  await expect.poll(async () => (await definitions(aside)).Container).toBe('host')
  await expect(aside.getByRole('link', { name: 'See its lineage' })).toHaveCount(0)
})

test('a shell that ended with status 127', async ({ page }) => {
  await open(page, '/events?kind=exit')
  await ledgerRow(page, '12:23:09.320Z').scrollIntoViewIfNeeded()
  await ledgerRow(page, '12:23:09.320Z').click()
  const aside = selectedEntry(page)
  await expect(aside.getByText('12:23:09.320Z, exit', { exact: true })).toBeVisible()
  await expect(aside.getByRole('heading', { level: 2 })).toHaveText('A process ended')
  await expect.poll(async () => (await definitions(aside)).PID).toBe('3961')
  expect((await definitions(aside)).Container).toBe('host')
})

test('the selected entry shows its exit status and working directory', async ({ page }) => {
  await open(page, '/events?kind=exit')
  await ledgerRow(page, '12:23:09.320Z').scrollIntoViewIfNeeded()
  await ledgerRow(page, '12:23:09.320Z').click()
  const aside = selectedEntry(page)
  await expect(aside.getByText('12:23:09.320Z, exit', { exact: true })).toBeVisible()
  await expect.poll(async () => (await definitions(aside))['Exit status']).toBe('127')
  expect((await definitions(aside))['Working directory']).toBe('/home/ometsuke')
  // The exec of the same shell reads the code of the process's end too.
  await open(page, '/events?kind=exec')
  await ledgerRow(page, '12:23:09.235Z').scrollIntoViewIfNeeded()
  await ledgerRow(page, '12:23:09.235Z').click()
  await expect.poll(async () => (await definitions(aside))['Exit status']).toBe('127')
  // A process the kernel's signal ended shows its signal where it ended, never a code of 0.
  await open(page, `/tree/${FULL_ID}`)
  await treeRow(page, 21423).click()
  await expect.poll(async () => (await definitions(selectedProcess(page))).Ended).toBe('12:27:59.525Z, SIGKILL')
  expect(await definitions(selectedProcess(page))).not.toHaveProperty('Exit status')
})

test('the process tree of lab-scenario, by its 12-character ID', async ({ page }) => {
  await open(page, '/tree/79468db89ca1')
  await expect(treeRows(page)).toHaveCount(6)
  await expect(treeRow(page, 21476).getByText('critical', { exact: true })).toBeVisible()
  await treeRow(page, 21476).click()
  const aside = selectedProcess(page)
  await expect(aside.getByText('pid 21476, lived 23 ms', { exact: true })).toBeVisible()
  await expect.poll(async () => (await definitions(aside))['Started by']).toBe('/bin/sh, pid 21466')
  expect(await definitions(aside)).toMatchObject({ Ended: '12:27:57.332Z', 'Exit status': '0', 'Working directory': '/' })
  await expect(aside.getByText('tcp_connect tcp 172.17.0.2:32950 -> 1.1.1.1:443', { exact: true })).toBeVisible()

  // The container's first process was killed when the container stopped.
  await treeRow(page, 21423).click()
  await expect(aside.getByText('pid 21423, lived 3.3 s', { exact: true })).toBeVisible()
  await expect.poll(async () => (await definitions(aside)).Ended).toBe('12:27:59.525Z, SIGKILL')
  expect((await definitions(aside)).Depth).toBe("The container's first process")

  await aside.getByRole('link', { name: 'Its entries in the ledger' }).click()
  await expect(page).toHaveURL(`/events?container=${FULL_ID}`)
  await expect(ledger(page)).toHaveAttribute('aria-rowcount', '14')
})

test('a process exec’d into the container reads the same on both screens', async ({ page }) => {
  const OUTSIDE = "Does not descend from the container's first process"
  await open(page, `/tree/${FULL_ID}`)
  const aside = selectedProcess(page)
  await treeRow(page, 21466).click()
  await expect(aside.getByText(/^pid 21466, /)).toBeVisible()
  await expect.poll(async () => (await definitions(aside)).Depth).toBe(OUTSIDE)
  await treeRow(page, 21476).click()
  await expect(aside.getByText(/^pid 21476, /)).toBeVisible()
  await expect.poll(async () => (await definitions(aside)).Depth).toBe(OUTSIDE)

  await open(page, '/events?kind=kprobe')
  await ledgerRow(page, '12:27:57.309Z').click()
  await expect.poll(async () => (await definitions(selectedEntry(page))).Lineage).toBe(OUTSIDE)
})

test('the overview counts the real recording', async ({ page }) => {
  await open(page, '/')
  const watch = page.getByRole('region', { name: 'The watch' })
  await expect(watch.locator('p').filter({ hasText: /^In the (last 15 minutes|15 minutes before 12:28 UTC) the kernel reported 53 events\. / })).toBeVisible()
  const strip = watch.locator('[aria-hidden="true"]').filter({ has: page.locator('[data-level]') })
  await expect(strip.locator(':scope > div')).toHaveCount(30)
  await expect(strip.locator('[data-level="high"]')).toHaveCount(1)
  await expect(watch.getByText(/^Each column is 30 seconds, each square about \d+ events\.$/)).toBeVisible()
  await expect(watch.getByText(/^By severity: 51 low, 0 medium, 2 high or critical\./)).toBeAttached()

  const latest = page.getByRole('table', { name: 'Latest entries' }).getByRole('row')
  await expect(latest).toHaveCount(6)
  await expect(latest.nth(0).getByRole('cell', { name: 'host', exact: true })).toBeVisible()
  await expect(latest.nth(1).getByRole('cell', { name: 'lab-scenario', exact: true })).toBeVisible()
  await expect(page.getByRole('banner')).toContainText('Hostometsuke-lab')
})

test.describe('replayed live', () => {
  test.use({ replay: { file: LAB, speed: 50 } })

  test('the real events arrive live', async ({ page }) => {
    await page.goto('/events')
    await expect(page.getByText(/^live, \d+ a minute$/)).toBeVisible()
    // The recording spans more than the counts' window: the rows beyond it are said apart.
    await expect(page.getByText(/^53 (of 53 entries|entries shown; \d+ in the window)/)).toBeVisible({ timeout: 30_000 })
    await expect(ledgerRows(page).first()).toContainText('12:27:59.531Z')
    await expect(ledger(page)).toHaveAttribute('aria-rowcount', '54')
  })
})
