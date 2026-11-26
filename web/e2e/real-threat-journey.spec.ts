import { readFile } from 'node:fs/promises'
import { join } from 'node:path'
import { test, expect } from '@playwright/test'
import type { components } from '../src/api/generated/schema'
import { REPO } from './paths.ts'
import { isolatedHost, livePolicy } from './lab/isolated-host.ts'

type S = components['schemas']
type Settings = { llm: { model: string; base_url: string } }

test.skip(process.env.OMETSUKE_LAB_BROWSER_PROTECTION !== '1' || process.platform !== 'linux', 'Requires the opted-in Tetragon and local Qwen lab.')
test.use({ trace: 'off', screenshot: 'off', video: 'off' })

test('live Chromium reviews a Qwen explanation and a withheld socket intervention on an exact monitored executable', async ({ page }) => {
  test.setTimeout(220_000)
  await isolatedHost(async ({ base, target, watcher, operatorToken, own, connect }) => {
    const get = async <T,>(path: string): Promise<T> => {
      const response = await page.request.get(base + path)
      expect(response.ok()).toBe(true)
      return await response.json() as T
    }
    const settings = await get<Settings>('/api/v1/settings/providers')
    expect(new URL(settings.llm.base_url).hostname).toBe('127.0.0.1')
    const model = process.env.OMETSUKE_LAB_MODEL_ID ?? 'ometsuke-local-qwen'
    expect(settings.llm.model).toBe(model)
    await expect.poll(async () => (await get<{ state: string }>('/api/v1/agent')).state).toBe('connected')
    // Use the same origin storage as an operator link, without putting the private fragment in test reports.
    await page.goto(base)
    await page.evaluate((token) => { sessionStorage.setItem('ometsuke-token', token) }, operatorToken)
    const reviewLoads: string[] = []
    const kernelModeRequests: string[] = []
    page.on('request', (request) => {
      const pathname = new URL(request.url()).pathname
      if (request.method() === 'POST' && /\/policies\/[^/]+\/(?:enforce|watch)$/u.test(pathname)) kernelModeRequests.push(pathname)
      if (request.method() === 'POST' && pathname === '/api/v1/policies/load') reviewLoads.push(pathname)
    })

    const load = async (reason: string, name: string, mode: 'TP_MODE_MONITOR_ONLY' | 'TP_MODE_MONITOR') => {
      await page.getByRole('button', { name: 'Check it against the schema' }).click()
      await expect(page.getByText('It matches the Tetragon 1.8.0 schema.')).toBeVisible()
      await page.getByLabel('Reason, kept in the audit log').fill(reason)
      await page.getByRole('button', { name: 'Seal and load' }).click()
      await expect(page).toHaveURL(base + '/policies/' + name)
      await expect.poll(async () => (await livePolicy(name))?.mode).toBe(mode)
    }
    await own(watcher)
    const template = await readFile(join(REPO, 'testdata/policies/ometsuke-lab-watch.yaml'), 'utf8')
    const watch = template.replace('ometsuke-lab-watch', watcher).replace('operator: Prefix, values: [/tmp/ometsuke-lab/]', 'operator: In, values: [' + JSON.stringify(target) + ']')
    expect(watch).toContain(JSON.stringify(target))
    await page.goto(base + '/policies/load')
    await page.getByLabel('TracingPolicy, as YAML').fill(watch)
    await load('Observe this private browser test executable.', watcher, 'TP_MODE_MONITOR_ONLY')
    await connect(true)
    const finding = async () => (await get<S['ThreatSignals']>('/api/v1/threat-signals')).signals.find((s) => s.target === target && s.response_policy)
    await expect.poll(async () => !!await finding(), { timeout: 20_000 }).toBe(true)
    const signal = await finding()
    if (!signal?.response_policy) throw new Error('The live observation no longer has its exact response definition.')
    expect(signal.evidence).toHaveLength(2)
    await page.goto(base + '/threats')
    const card = page.getByRole('region', { name: signal.title }).filter({ hasText: target })
    for (const evidence of signal.evidence) {
      await card.getByRole('link', { name: evidence.label }).click()
      await expect(page.getByRole('complementary', { name: 'Selected entry' })).toContainText(target)
      expect(new URL(page.url()).searchParams.get('entry')).toBe(evidence.entry_id)
      await page.goBack()
    }
    await card.getByRole('link', { name: 'Explain with AI' }).click()
    await page.getByLabel('Your question').fill('What do these two observations establish, and what remains uncertain? Cite the evidence.')
    const answered = page.waitForResponse((r) => new URL(r.url()).pathname === '/api/v1/assist' && r.request().method() === 'POST', { timeout: 90_000 })
    await page.getByRole('button', { name: 'Ask assistant' }).click()
    const response = await answered
    expect(response.status()).toBe(200)
    expect(response.request().postDataJSON()).toMatchObject({ section: 'threats', signal_id: signal.id })
    expect(response.request().postData() ?? '').not.toContain(target)
    const answer = await response.json() as S['AssistResponse']
    expect(answer.model).toBe(model)
    expect(answer.claims.some((claim) => claim.refs.length > 0)).toBe(true)
    await expect(page.getByRole('region', { name: 'Sources' })).toBeVisible()
    await page.goBack()
    await card.getByRole('link', { name: 'Review response policy' }).click()
    const draft = signal.response_policy
    await own(draft.name)
    await expect(page.getByLabel('TracingPolicy, as YAML')).toHaveValue(draft.text)
    expect(draft.text).toContain(JSON.stringify(target))
    await load('Review the generated exact response in monitor mode.', draft.name, 'TP_MODE_MONITOR')
    await page.goto(base + '/protection')
    await page.getByLabel('Monitored policy').selectOption(draft.name)
    const armReason = 'Review the next withheld intervention on this test load.'
    await page.getByLabel('Type the policy name to confirm').fill(draft.name)
    await page.getByLabel('Reason for this change').fill(armReason)
    await page.getByRole('button', { name: 'Activate automatic monitoring' }).click()
    await expect(page.getByRole('heading', { name: 'Automatic monitoring armed' })).toBeVisible()
    expect((await livePolicy(draft.name))?.withheld).toBe(0)
    await connect(false)
    await connect(false)
    expect((await livePolicy(draft.name))?.withheld).toBe(0)
    await connect(true)
    await expect(page.getByRole('heading', { name: 'Proposal awaiting review' })).toBeVisible({ timeout: 18_000 })
    const profile = await get<S['ProtectionView']>('/api/v1/protection')
    const query = new URLSearchParams({ protection_revision: profile.revision })
    const proposalPath = '/policies/' + draft.name + '/enforce?' + query.toString()
    const link = page.getByRole('link', { name: 'Review enforcement proposal' })
    await expect(link).toHaveAttribute('href', proposalPath)
    const preview = () => page.waitForResponse((r) => r.url() === base + '/api/v1' + proposalPath && r.request().method() === 'GET')
    const checked = preview()
    await link.click()
    expect((await checked).status()).toBe(200)
    await expect(page.getByRole('button', { name: 'Confirm enforcement' })).toBeVisible()
    await page.getByRole('link', { name: 'Return to protection' }).click()
    const matched = await livePolicy(draft.name)
    expect(matched).toMatchObject({ mode: 'TP_MODE_MONITOR', state: 'TP_STATE_ENABLED', enforced: 0 })
    expect(matched?.withheld).toBeGreaterThan(0)
    const disarmReason = 'Close the private browser monitoring profile.'
    await page.getByLabel('Type the policy name to confirm').fill(draft.name)
    await page.getByLabel('Reason for this change').fill(disarmReason)
    await page.getByRole('button', { name: 'Return to manual control' }).click()
    await expect(page.getByRole('heading', { name: 'Manual control' })).toBeVisible()
    const closed = preview()
    await page.goto(base + proposalPath)
    expect((await closed).status()).toBe(409)
    await expect(page.getByRole('alert')).toContainText('This proposal is no longer current.')
    await expect(page.getByRole('button', { name: 'Confirm enforcement' })).toHaveCount(0)
    await page.goto(base + '/audit')
    await expect(page.getByText(armReason, { exact: true })).toBeVisible()
    await expect(page.getByText(disarmReason, { exact: true })).toBeVisible()
    expect(reviewLoads).toHaveLength(2)
    expect(kernelModeRequests).toEqual([])
    expect((await livePolicy(draft.name))?.mode).toBe('TP_MODE_MONITOR')
    console.log('The local model cited ' + String(answer.sources.length) + ' local facts; Chromium followed 2 ledger entries, 2 monitor loads, 2 controls, and observed ' + String(matched?.withheld) + ' withheld interventions.')
  })
})
