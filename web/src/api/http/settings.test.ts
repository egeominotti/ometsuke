import { expect, it } from 'vitest'
import { createHttpSettings } from './settings'

it('maps the configuration, thresholds and current budget without supplying defaults', async () => {
  const view = {
    links: [{ name: 'jev', role: 'a judge', address: 'set TYPESAFE_API_KEY to use it', state: 'not configured', tone: 'muted' }],
    links_note: 'The graph pins the judge.', judgment: { low: '0.15', high: '0.85', cut: '0.90', note: '', budget_percent: 118,
      when_out: [{ label: 'Stop judging and only record', selected: true }], when_out_note: 'The cap applies.' },
    access: { rows: [{ label: 'Always', value: 'Kept' }], redact: { checked: true, label: 'Redact', note: 'Patterns only.' } },
  }
  let path = ''
  const settings = createHttpSettings({ fetch(input) {
    path = new URL(new Request(input).url).pathname
    return Promise.resolve(Response.json(view))
  } })
  const result = await settings.read()
  expect(path).toBe('/api/v1/settings')
  expect(result).toEqual({ links: view.links, linksNote: view.links_note, access: view.access,
    judgment: { low: '0.15', high: '0.85', cut: '0.90', note: '', budgetPercent: 118, whenOut: view.judgment.when_out, whenOutNote: 'The cap applies.' } })
})
