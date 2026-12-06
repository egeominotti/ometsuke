import { matchPath } from 'react-router'
import type { AssistRequest } from '@/api/client'
import type { GuideKey } from '@/domain/helpGuides'

export type HelpRequest = Omit<AssistRequest, 'question' | 'draft_policy'>
interface HelpRoute {
  guide: GuideKey
  request: HelpRequest
}

const SECTIONS = ['events', 'alerts', 'threats', 'graphs', 'decisions', 'policies', 'health', 'audit', 'settings'] as const

/** Only recognized route fields enter a request. Fragments, unrelated query parameters and form values never do. */
export function helpRoute(path: string, query: URLSearchParams, firstRun = false): HelpRoute {
  if (firstRun || matchPath('/first-run', path)) return { guide: query.get('guide') === 'replay' ? 'replay' : 'onboarding', request: { section: 'onboarding', topic: 'install' } }
  if (matchPath('/', path)) return { guide: 'overview', request: { section: 'overview' } }
  if (matchPath('/kernel-live', path)) return { guide: 'kernelLive', request: { section: 'tree', topic: 'kernel-live' } }
  if (matchPath('/memory/:pid?', path)) return { guide: 'memory', request: { section: 'tree', topic: 'memory-forensics' } }
  if (matchPath('/forensics', path)) return { guide: 'forensics', request: { section: 'audit', topic: 'dfir-sweep' } }
  if (matchPath('/threats/timeline', path)) return { guide: 'timeline', request: { section: 'threats', topic: 'incident-timeline' } }
  if (matchPath('/graphs/catalog', path)) return { guide: 'graphCatalog', request: { section: 'graphs' } }
  if (matchPath('/graphs/compare', path)) return { guide: 'graphCompare', request: { section: 'graphs' } }
  if (matchPath('/graphs/editor', path)) return { guide: 'graphEditor', request: { section: 'graphs' } }
  if (matchPath('/nodes', path)) return { guide: 'nodes', request: { section: 'health' } }
  if (matchPath('/governance', path)) return { guide: 'governance', request: { section: 'audit' } }
  if (matchPath('/actions/execute', path)) return { guide: 'actionExecute', request: { section: 'decisions' } }
  if (matchPath('/protection/egress/live', path)) return { guide: 'firewallLive', request: { section: 'policies', topic: 'firewall-live' } }
  if (matchPath('/protection/egress', path)) return { guide: 'egress', request: { section: 'policies' } }
  if (matchPath('/protection/autonomous', path)) return { guide: 'autonomy', request: { section: 'policies', topic: 'autonomy' } }
  if (matchPath('/protection', path)) return { guide: 'protection', request: { section: 'policies', topic: 'protection' } }
  if (matchPath('/model-usage', path)) return { guide: 'usage', request: { section: 'settings', topic: 'model-usage' } }
  if (matchPath('/assist', path)) return { guide: 'assistant', request: { section: 'navigation' } }
  if (matchPath('/settings/providers', path)) return { guide: 'providers', request: { section: 'providers', topic: 'provider-setup' } }
  if (matchPath('/policies/hardening', path)) return { guide: 'hardening', request: { section: 'policies', topic: 'kernel-hardening' } }
  if (matchPath('/policies/load', path)) {
    const stored = policyName(query.get('copy') ?? query.get('name'))
    return { guide: query.get('guide') === '1' ? 'guided' : 'load', request: { section: 'policies', topic: 'policy-load', ...stored } }
  }
  const policy = matchPath('/policies/:name/:mode?', path)
  if (policy && [undefined, 'watch', 'enforce'].includes(policy.params.mode)) {
    const { mode, name } = policy.params
    const guide = mode === 'enforce' ? 'enforce' : mode === 'watch' ? 'watch' : 'policy'
    return { guide, request: { section: 'policies', topic: guide === 'policy' ? 'policy-detail' : guide === 'watch' ? 'policy-watch' : 'policy-enforce', ...policyName(name) } }
  }
  const decision = matchPath('/decisions/:id', path)
  if (decision) {
    const digits = decision.params.id?.replace(/^0+/u, '')
    const id = digits && /^[1-9]\d{0,18}$/u.test(digits) && (digits.length < 19 || digits <= '9223372036854775807') ? digits.padStart(4, '0') : undefined
    return { guide: 'case', request: { section: 'decisions', topic: 'case-detail', ...(id && { case_id: id }) } }
  }
  const tree = matchPath('/tree/:container?', path)
  if (tree) return { guide: 'tree', request: { section: 'tree' } }
  for (const section of SECTIONS) {
    if (matchPath('/' + section, path)) {
      const entry = section === 'events' ? query.get('entry') : null
      return { guide: section, request: { section, ...(section !== 'alerts' && selectedAnchors(section, query)), ...(entry && /^[\w-]{1,128}$/u.test(entry) && { entry_id: entry }) } }
    }
  }
  return { guide: 'navigation', request: { section: 'navigation' } }
}

function policyName(value: string | null | undefined) {
  return value && value.length <= 253 && value.split('.').every((label) => /^[a-z0-9](?:[-a-z0-9]{0,61}[a-z0-9])?$/u.test(label))
    ? { policy_name: value } : {}
}


export function selectedAnchors(section: AssistRequest['section'], query: URLSearchParams, draft = false) {
  const valid = (name: string) => {
    const value = query.get(name)
    return value && /^[a-zA-Z0-9_.:-]{1,128}$/u.test(value) ? value : undefined
  }
  const alert = section === 'alerts' ? query.get('alert_id') : null
  const signal = section === 'threats' || (section === 'policies' && draft) ? valid('signal_id') : undefined
  const graph = section === 'graphs' ? valid('graph_name') : undefined
  const step = graph ? valid('graph_step') : undefined
  return { ...(alert && /^[a-f0-9]{64}$/iu.test(alert) && { alert_id: alert }), ...(signal && { signal_id: signal }), ...(graph && { graph_name: graph }), ...(step && { graph_step: step }) }
}
