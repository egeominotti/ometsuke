import type { AssistRequest, AssistResponse } from '../api/client'

export function fixtureAssist(request: AssistRequest): Promise<AssistResponse> {
  const draft = request.section === 'policies' && request.draft_policy
  return Promise.resolve({
    model: 'example-model',
    claims: [{ text: 'The recorded process opened the application configuration file.', refs: [1] }],
    sources: [{ n: 1, label: 'File open recorded for /srv/app/settings.json' }],
    ...(draft && { draft: { activity: 'files', scope: 'exact', name: 'watch-app-settings', path: '/srv/app/settings.json' } }),
  })
}
