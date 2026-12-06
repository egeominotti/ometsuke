import { expect, test } from './binary.ts'
import { open } from './screens.ts'

test('browses curated policy and graph catalogs on the real binary', async ({ page, console }) => {
  await open(page, console.link())
  await open(page, console.base + '/policies/load?catalog=1')
  await expect(page.getByText('Showing 116 of 116 curated monitor-first templates.')).toBeVisible()
  await expect(page.getByRole('heading', { name: 'AI Agent Credential & API Key Read' })).toBeVisible()
  await expect(page.getByRole('button', { name: /Reverse shell connections/ })).toBeVisible()
  await page.getByRole('button', { name: /^Kernel hardening \(24\)$/ }).click()
  await expect(page.getByRole('heading', { name: 'eBPF program loading' })).toBeVisible()
  await page.getByRole('button', { name: /^All \(116\)$/ }).click()
  await page.getByRole('link', { name: 'Review and load in watch mode' }).first().click()
  await expect(page.getByLabel('TracingPolicy, as YAML')).toContainText('ometsuke-ai-agent-credential-read')

  await open(page, console.base + '/policies/hardening')
  await expect(page.getByRole('heading', { name: 'Kernel hardening' })).toBeVisible()
  await expect(page.getByText('Host sysctl & LSM posture audit')).toBeVisible()
  await expect(page.getByText('Showing 24 kernel hardening controls across 4 defense layers.')).toBeVisible()
  await expect(page.getByRole('button', { name: /Runtime \/proc\/sys\/kernel writes/ })).toBeVisible()

  await open(page, console.base + '/graphs/catalog')
  await expect(page.getByText('Showing 17 of 17 curated CEL decision graphs.')).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Container escape' })).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Credential theft' })).toBeVisible()

  await open(page, console.base + '/threats/timeline')
  await expect(page.getByRole('heading', { name: 'Incident timeline' })).toBeVisible()

  await open(page, console.base + '/kernel-live')
  await expect(page.getByRole('heading', { name: 'Kernel live' })).toBeVisible()
  await expect(page.getByRole('group', { name: /Real-time relationship diagram/ })).toBeVisible()

  await open(page, console.base + '/protection/egress/live')
  await expect(page.getByRole('heading', { name: 'Firewall live' })).toBeVisible()
  await expect(page.getByRole('group', { name: /Real-time firewall flow diagram/ })).toBeVisible()

  await open(page, console.base + '/memory')
  await expect(page.getByRole('heading', { name: 'Memory forensics' })).toBeVisible()
  await expect(page.getByRole('group', { name: /Virtual memory layout and RAM composition/ })).toBeVisible()

  await open(page, console.base + '/forensics')
  await expect(page.getByRole('heading', { name: 'DFIR sweep' })).toBeVisible()
  await expect(page.getByRole('group', { name: /Host DFIR integrity radar/ })).toBeVisible()
})

test('opens Nodes and saves a sealed cluster-wide watch policy on the real binary', async ({ page, console }) => {
  await open(page, console.link())
  await page.getByRole('link', { name: 'Nodes', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Nodes' })).toBeVisible()
  await page.getByLabel('Catalog template (optional)').selectOption('credential-theft')
  await expect(page.getByLabel('Policy name')).toHaveValue('ometsuke-credential-theft')
  await page.getByLabel('Reason, kept in the audit seal').fill('Baseline cluster watch')
  await page.getByRole('button', { name: 'Seal and assign policy' }).click()
  await expect(page.getByText(/Assigned ometsuke-credential-theft/)).toBeVisible()
})

test('saves Slack and Syslog alert channels on the real binary', async ({ page, console }) => {
  await open(page, console.link())
  await page.getByRole('link', { name: 'Alert', exact: true }).click()
  await page.getByRole('button', { name: /Slack · Off/ }).click()
  await page.getByLabel('Slack webhook URL').fill('http://127.0.0.1:1/slack-hook')
  await page.getByRole('button', { name: 'Save Slack settings' }).click()
  await expect(page.getByText('Slack settings saved.')).toBeVisible()

  await page.getByRole('button', { name: /Syslog · Off/ }).click()
  await page.getByLabel('Syslog host').fill('127.0.0.1')
  await page.getByRole('button', { name: 'Save Syslog settings' }).click()
  await expect(page.getByText('Syslog settings saved.')).toBeVisible()
})

test('refuses PID 1 cleanly in the sealed E-7 action dialog on the real binary', async ({ page, console, guard }) => {
  guard.allow(/status of 400 .*\/api\/v1\/actions\/execute\)$/)
  await open(page, console.link())
  await open(page, console.base + '/actions/execute?kind=kill-process&pid=1')
  await page.getByLabel(/Type 1 to confirm/).fill('1')
  await page.getByLabel('Reason, kept in the audit log').fill('Test refusal of init')
  await page.getByRole('button', { name: 'Seal and execute' }).click()
  await expect(page.getByRole('alert')).toBeVisible()
})

test('compares graphs and saves a sealed graph revision on the real binary', async ({ page, console }) => {
  await open(page, console.link())
  await open(page, console.base + '/graphs/compare?graph=exec-in-container')
  await expect(page.getByRole('heading', { name: 'Compare decision graphs' })).toBeVisible()
  await page.getByRole('button', { name: 'Compare replay' }).click()
  await expect(page.getByText(/sampled entries changed outcome/)).toBeVisible()

  await open(page, console.base + '/graphs/editor?graph=exec-in-container')
  await expect(page.getByRole('heading', { name: 'Graph editor' })).toBeVisible()
  await page.getByRole('button', { name: 'Bump revision' }).click()
  await expect(page.getByText(/Valid graph exec-in-container revision 2/)).toBeVisible()
  await page.getByLabel('Reason, kept in the audit log').fill('Verified graph revision 2 in e2e')
  await page.getByRole('button', { name: 'Seal and save revision' }).click()
  await expect(page.getByText(/Saved exec-in-container revision 2/)).toBeVisible()
})
