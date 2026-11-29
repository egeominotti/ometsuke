import { printable } from '@/domain/ids'
import { type WatchSettings, watchPathProblem } from '@/domain/watchPolicy'
import { useLocation, useSearchParams } from 'react-router'
import { usePending } from '@/api/hooks/usePending'
import { StatePanel } from '@/components/StatePanel'
import { useEscapeTo } from './EnforcePage'
import { CatalogPicker } from './CatalogPicker'
import { GuidedSetup } from './GuidedSetup'
import { SignalPolicy } from './SignalPolicy'
import { LoadForm } from './LoadForm'

function suggestedSettings(state: unknown): WatchSettings | undefined {
  if (!state || typeof state !== 'object' || !('suggestion' in state)) return
  const draft = state.suggestion
  if (!draft || typeof draft !== 'object' || !('activity' in draft) || !('scope' in draft)
      || !('path' in draft) || !('name' in draft)) return
  const { activity, scope, path, name } = draft
  if ((activity !== 'files' && activity !== 'connections') || scope !== 'exact'
      || typeof path !== 'string' || printable(path) !== path || watchPathProblem(path, activity, scope)
      || typeof name !== 'string' || !/^[a-z0-9][a-z0-9-]{0,61}[a-z0-9]$|^[a-z0-9]$/u.test(name)) return
  return { activity, scope, path, name }
}

export function LoadPage() {
  const state: unknown = useLocation().state
  const [search] = useSearchParams()
  const signal = search.get('signal')
  const copy = search.get('copy')
  const catalogId = search.get('catalog')
  const caseId = search.get('case')
  const draftName = search.get('draft')
  const name = copy ?? search.get('name')
  useEscapeTo('/policies')
  const kept = usePending(['policies', 'kept', name], (c) => c.policies.policy(name ?? ''), signal === null && catalogId === null && caseId === null && draftName === null && name !== null)
  const catalog = usePending(['catalog', 'policies'], (c) => c.catalog.policies(), catalogId !== null && catalogId !== '1')
  const caseDraft = usePending(['proposals', 'case-draft', caseId], (c) => c.proposals.draftCasePolicy(caseId ?? ''), caseId !== null)
  const agentDrafts = usePending(['proposals', 'policy-drafts'], (c) => c.proposals.policyDrafts(), draftName !== null)
  if (signal !== null) return <SignalPolicy key={signal} id={signal} />
  if (catalogId === '1') return <CatalogPicker />
  if (caseId !== null) {
    if (caseDraft.status === 'ready') {
      return <LoadForm key={'case-' + caseId} initialText={caseDraft.data.yaml} />
    }
    if (caseDraft.status === 'loading') return <StatePanel state="loading">Drafting unproven monitor-mode policy from case evidence</StatePanel>
    return <StatePanel state="error">{caseDraft.status === 'unavailable' ? caseDraft.why.text : caseDraft.message}</StatePanel>
  }
  if (draftName !== null) {
    if (agentDrafts.status === 'ready') {
      const found = agentDrafts.data.find((d) => d.name === draftName)
      if (!found) return <StatePanel state="error">Agent policy draft {printable(draftName)} was not found.</StatePanel>
      return <LoadForm key={'draft-' + found.name} initialText={found.yaml} />
    }
    if (agentDrafts.status === 'loading') return <StatePanel state="loading">Reading agent policy draft</StatePanel>
    return <StatePanel state="error">{agentDrafts.status === 'unavailable' ? agentDrafts.why.text : agentDrafts.message}</StatePanel>
  }
  if (catalogId !== null) {
    if (catalog.status === 'ready') {
      const found = catalog.data.find((item) => item.id === catalogId)
      if (!found) return <StatePanel state="error">Catalog policy {printable(catalogId)} was not found.</StatePanel>
      return <LoadForm key={'catalog-' + found.id} initialText={found.yaml} />
    }
    if (catalog.status === 'loading') return <StatePanel state="loading">Reading the catalog policy</StatePanel>
    return <StatePanel state="error">{catalog.status === 'unavailable' ? catalog.why.text : catalog.message}</StatePanel>
  }
  if (name !== null) {
    if (kept.status === 'ready') {
      if (copy === null) return <LoadForm key={'kept-' + name} keptText={kept.data.text} />
      return <LoadForm key={'copy-' + name} copy={{ name, text: kept.data.text }} />
    }
    if (kept.status === 'loading') return <StatePanel state="loading">Reading the kept policy</StatePanel>
    return <StatePanel state="error">{kept.status === 'unavailable' ? kept.why.text : kept.message}</StatePanel>
  }
  const tunedYaml =
    state !== null && typeof state === 'object' && 'tunedYaml' in state && typeof state.tunedYaml === 'string'
      ? state.tunedYaml
      : undefined
  if (tunedYaml !== undefined) return <LoadForm key="tuned" initialText={tunedYaml} />
  return search.get('guide') === '1' ? <GuidedSetup initial={suggestedSettings(state)} /> : <LoadForm key="new" />
}
