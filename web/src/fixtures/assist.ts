import { ProblemError, type AssistRequest, type AssistResponse } from '../api/client'
import { HELP, type GuideKey } from '../domain/helpGuides'
import { SAMPLE_TOPOLOGY } from './graph-topology'
import { fixtureThreats } from './threats'

const topics: Record<NonNullable<AssistRequest['topic']>, GuideKey> = {
  'case-detail': 'case', 'policy-detail': 'policy', 'policy-load': 'load', 'policy-enforce': 'enforce', 'policy-watch': 'watch',
  install: 'onboarding', 'provider-setup': 'providers', protection: 'protection', autonomy: 'autonomy', 'model-usage': 'usage',
  'kernel-live': 'kernelLive', 'firewall-live': 'firewallLive', 'memory-forensics': 'memory',
  'dfir-sweep': 'forensics', 'kernel-hardening': 'hardening', 'incident-timeline': 'timeline',
}

export function fixtureAssist(request: AssistRequest): Promise<AssistResponse> {
  return Promise.resolve().then(() => answer(request))
}

function answer(request: AssistRequest): AssistResponse {
  const draft = request.section === 'policies' && request.draft_policy
  const model = 'example-model'
  if (request.signal_id) {
    const signal = fixtureThreats.signals.find((finding) => finding.id === request.signal_id)
    if (!signal) throw new ProblemError({ status: 409, title: 'Signal unavailable', detail: 'Refresh Threat signals to review the current sample.' })
    const sources = signal.evidence.map((e, i) => ({ n: i + 1, label: e.label }))
    return { model, claims: [{ text: signal.detail, refs: sources.map((s) => s.n) }], sources,
      ...(draft && { draft: { activity: signal.activity, scope: 'exact', name: 'watch-observed-executable', path: signal.target } }),
    }
  }
  if (request.graph_step && request.graph_name === SAMPLE_TOPOLOGY.name) {
    const step = SAMPLE_TOPOLOGY.nodes.find((node) => node.id === request.graph_step)
    if (step) return { model, claims: [{ text: step.label + ' ' + step.rule, refs: [1] }], sources: [{ n: 1, label: 'Installed graph · ' + SAMPLE_TOPOLOGY.name + ' · ' + step.id }] }
  }
  if (draft) return {
    model, claims: [{ text: 'The recorded process opened the application configuration file.', refs: [1] }],
    sources: [{ n: 1, label: 'File open recorded for /srv/app/settings.json' }],
    draft: { activity: 'files', scope: 'exact', name: 'watch-app-settings', path: '/srv/app/settings.json' },
  }
  const guide = HELP[request.topic ? topics[request.topic] : request.section]
  return { model, claims: [{ text: guide.guide, refs: [1] }], sources: [{ n: 1, label: guide.title + ' · local page guide' }] }
}
