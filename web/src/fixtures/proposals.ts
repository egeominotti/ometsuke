import type { ConsoleClient } from '../api/client'
import type { components } from '../api/generated/schema'

type S = components['schemas']

const SAMPLE_CASE_YAML = `apiVersion: cilium.io/v1alpha1
kind: TracingPolicy
metadata:
  name: ometsuke-case-0142-watch
spec:
  options:
    - name: policy-mode
      value: monitor
  kprobes:
    - call: tcp_connect
      syscall: false
      args:
        - index: 0
          type: sock
      selectors:
        - matchBinaries:
            - operator: In
              values: ["/tmp/.x/kworkerd"]
          matchActions:
            - action: Post
`

export function fixtureProposals(initial: { drafts?: S['PolicyDraft'][]; recommendations?: Record<string, S['CaseRecommendation'][]> } = {}): ConsoleClient['proposals'] {
  const drafts = initial.drafts ?? []
  const recommendations = initial.recommendations ?? {}
  return {
    policyDrafts: () => Promise.resolve(drafts),
    caseRecommendations: (id) => Promise.resolve(recommendations[id] ?? []),
    draftCasePolicy: (id) => {
      const numeric = Number.parseInt(id, 10)
      const caseId = Number.isNaN(numeric) ? 142 : numeric
      return Promise.resolve({
        case_id: caseId,
        name: `ometsuke-case-${String(caseId).padStart(4, '0')}-watch`,
        title: 'Watch connections from /tmp/.x/kworkerd',
        summary: `Monitor-first TracingPolicy drafted from case ${String(caseId).padStart(4, '0')}. Unproven until loaded in watch mode on Linux.`,
        mode: 'monitor',
        standing: 'unproven',
        activity: 'connections',
        target: '/tmp/.x/kworkerd',
        yaml: SAMPLE_CASE_YAML.replace('0142', String(caseId).padStart(4, '0')),
        problems: [],
      })
    },
  }
}
