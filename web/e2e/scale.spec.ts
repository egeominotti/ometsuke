/* The process tree at its limit: a container that ran 2,000 processes (the tree's bound, TreeLimit),
   five levels deep. Stepping through it with the arrow keys stays within a frame: a press moves the
   selection in less than 16 ms (the median of 40), measured in the page from the key to the newly
   selected row. Measured on 2026-11-25 on an Apple Silicon Mac: 7.0 ms before the lines were
   memoised, 2.2 ms after (slowest 18.6 and 6.8 ms). */
import { readFileSync } from 'node:fs'
import { expect, test } from './binary.ts'
import { CHECKOUT, RECORDINGS } from './paths.ts'
import { CHECKOUT_CONTAINER, open, treeRows } from './screens.ts'

const PROCESSES = 2000
const PRESSES = 40
const FRAME = 16

type Exec = { process_exec: { process: Record<string, unknown> }; node_name: string; time: string }

/** The container's first process from the checkout story, then 1,999 below it, five levels deep. */
function lines(): string[] {
  const first = readFileSync(CHECKOUT, 'utf8')
    .split('\n')
    .find((l) => l.includes('"process_exec"') && l.includes('"in_init_tree":true'))
  if (first === undefined) throw new Error('the checkout story has no first process')
  const init = JSON.parse(first) as Exec
  const id = (n: number) => Buffer.from(`lab-vm-01:${String(9_600_000_000_000 + n)}:${String(60_000 + n)}`).toString('base64')
  const out = [first]
  for (let n = 1; n < PROCESSES; n++) {
    // Each process's parent is the one five before it, or the first process: chains five deep.
    const parent = n <= 5 ? (init.process_exec.process.exec_id as string) : id(n - 5)
    const at = new Date(Date.parse(init.time) + n * 10).toISOString()
    const process = { ...init.process_exec.process, exec_id: id(n), pid: 60_000 + n, parent_exec_id: parent, binary: '/usr/bin/worker', arguments: `--job ${String(n)}`, flags: 'execve clone', start_time: at }
    out.push(JSON.stringify({ ...init, process_exec: { process }, time: at }))
  }
  return out
}

test.use({ replay: { lines: lines(), sidecar: `${RECORDINGS}/checkout-attack.jsonl.containers.json` } })

test('stepping through 2,000 processes with the arrow keys takes less than a frame a press', async ({ page }) => {
  test.setTimeout(120_000)
  // The replay is over once the newest entry is the last process's.
  const last = `--job ${String(PROCESSES - 1)}`
  await expect
    .poll(async () => ((await (await page.request.get('/api/v1/entries?limit=1')).json()) as { entries: { process: { args: string } }[] }).entries[0]?.process.args, { timeout: 30_000 })
    .toBe(last)
  await open(page, `/tree/${CHECKOUT_CONTAINER}`)
  await expect(treeRows(page)).toHaveCount(PROCESSES)
  await treeRows(page).first().focus()
  const times = await page.evaluate(async (presses) => {
    const spent: number[] = []
    for (let i = 0; i < presses; i++) {
      const from = document.activeElement as HTMLElement
      const next = new Promise<void>((done) => {
        const watch = new MutationObserver(() => {
          if (document.querySelector('[role="treegrid"] [aria-selected="true"]') !== null && document.activeElement !== from) {
            watch.disconnect()
            done()
          }
        })
        watch.observe(document.body, { subtree: true, attributes: true, attributeFilter: ['aria-selected'] })
      })
      const start = performance.now()
      from.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true }))
      await next
      spent.push(performance.now() - start)
      // Let the frame end before the next press, as a person's next key would.
      await new Promise((frame) => requestAnimationFrame(() => setTimeout(frame, 0)))
    }
    return spent
  }, PRESSES)
  const sorted = [...times].sort((a, b) => a - b)
  const median = sorted[Math.floor(sorted.length / 2)] ?? Infinity
  test.info().annotations.push({ type: 'arrow key', description: `median ${median.toFixed(1)} ms, slowest ${String(sorted.at(-1)?.toFixed(1))} ms over ${String(PRESSES)} presses` })
  expect(median).toBeLessThan(FRAME)
})
