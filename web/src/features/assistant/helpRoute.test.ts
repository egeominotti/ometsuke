import { expect, it } from 'vitest'
import { helpRoute, selectedAnchors } from './helpRoute'

it.each([
  ['/', 'overview', undefined], ['/events', 'events', undefined], ['/health', 'health', undefined],
  ['/graphs', 'graphs', undefined], ['/tree/abc', 'tree', undefined], ['/decisions', 'decisions', undefined],
  ['/decisions/0142', 'decisions', 'case-detail'], ['/audit', 'audit', undefined], ['/settings', 'settings', undefined],
  ['/settings/providers', 'providers', 'provider-setup'], ['/first-run', 'onboarding', 'install'],
  ['/policies', 'policies', undefined], ['/policies/sample', 'policies', 'policy-detail'],
  ['/policies/sample/enforce', 'policies', 'policy-enforce'], ['/policies/sample/watch', 'policies', 'policy-watch'],
  ['/policies/load?guide=1', 'policies', 'policy-load'], ['/policies/load', 'policies', 'policy-load'],
  ['/unknown/private?key=synthetic', 'navigation', undefined], ['/assist?section=graphs', 'navigation', undefined],
  ['/threats', 'threats', undefined], ['/protection', 'policies', 'protection'],
  ['/kernel-live', 'tree', 'kernel-live'], ['/memory', 'tree', 'memory-forensics'], ['/memory/4242', 'tree', 'memory-forensics'],
  ['/forensics', 'audit', 'dfir-sweep'], ['/protection/egress/live', 'policies', 'firewall-live'],
  ['/policies/hardening', 'policies', 'kernel-hardening'], ['/threats/timeline', 'threats', 'incident-timeline'],
  ['/graphs/catalog', 'graphs', undefined],
])('maps %s to its own assistant context', (url, section, topic) => {
  const where = new URL(url, 'http://localhost')
  const { request } = helpRoute(where.pathname, where.searchParams)
  expect(request.section).toBe(section)
  expect(request.topic).toBe(topic)
  expect(JSON.stringify(request)).not.toMatch(/private|synthetic/)
})

it('ignores arbitrary address contents and keeps the name of a reviewed policy', () => {
  const query = new URLSearchParams('key=example&reason=draft&name=other&signal_id=unrelated')
  expect(helpRoute('/policies/local-policy/enforce', query).request).toEqual({ section: 'policies', topic: 'policy-enforce', policy_name: 'local-policy' })
  expect(helpRoute('/policies/load', query).request).toEqual({ section: 'policies', topic: 'policy-load', policy_name: 'other' })
  expect(helpRoute('/missing/private', query).request).toEqual({ section: 'navigation' })
})

it('keeps selected policies with dotted names and normalizes the public case number', () => {
  const context = (path: string) => helpRoute(path, new URLSearchParams()).request
  expect(context('/decisions/1').case_id).toBe('0001')
  expect(context('/decisions/00000142').case_id).toBe('0142')
  expect(context('/decisions/00000').case_id).toBeUndefined()
  expect(context('/decisions/10000000000000001').case_id).toBe('10000000000000001')
  expect(context('/policies/tenant.policy').policy_name).toBe('tenant.policy')
  const external = Array.from({ length: 4 }, (_, i) => 'a'.repeat(i < 3 ? 63 : 61)).join('.')
  expect(context('/policies/' + external).policy_name).toBe(external)
  expect(context('/policies/' + external + 'x').policy_name).toBeUndefined()
})

it('accepts an alert record ID in the assistant and ignores unrelated address text', () => {
  const id = '34ab'.repeat(16)
  expect(selectedAnchors('alerts', new URLSearchParams({ alert_id: id }))).toEqual({ alert_id: id })
  expect(selectedAnchors('alerts', new URLSearchParams({ alert_id: 'private-URL-fragment' }))).toEqual({})
  expect(selectedAnchors('events', new URLSearchParams({ alert_id: id }))).toEqual({})
})
