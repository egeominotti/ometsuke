import { printable } from '@/domain/ids'
import { type WatchSettings, watchPathProblem } from '@/domain/watchPolicy'
import { useLocation, useSearchParams } from 'react-router'
import { usePending } from '@/api/hooks/usePending'
import { AppLink } from '@/components/AppLink'
import { PageHeader } from '@/components/PageHeader'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { useEscapeTo } from './EnforcePage'
import { CatalogPicker } from './CatalogPicker'
import { GuidedSetup } from './GuidedSetup'
import { SignalPolicy } from './SignalPolicy'
import { LoadForm } from './LoadForm'

const LOAD_CRUMB = { label: 'Policies', to: '/policies' }

function LoadState({ state, message, onRetry }: { state: 'loading' | 'error'; message: string; onRetry?: () => void }) {
  return (
    <div className="flex w-full max-w-[680px] flex-col gap-[16px]">
      <PageHeader seal={<SectionSeal icon="enforce" size={32} />} title="Load a policy in watch mode" crumb={LOAD_CRUMB} />
      <StatePanel state={state} onRetry={onRetry}>
        {message}
      </StatePanel>
      <AppLink href="/policies" className="text-[13px] leading-5">
        Back to policies
      </AppLink>
    </div>
  )
}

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
    if (caseDraft.status === 'loading') return <LoadState state="loading" message="Drafting unproven monitor-mode policy from case evidence" />
    return (
      <LoadState
        state="error"
        message={caseDraft.status === 'unavailable' ? caseDraft.why.text : caseDraft.message}
        onRetry={caseDraft.status === 'error' ? () => caseDraft.retry() : undefined}
      />
    )
  }
  if (draftName !== null) {
    if (agentDrafts.status === 'ready') {
      const found = agentDrafts.data.find((d) => d.name === draftName)
      if (!found) return <LoadState state="error" message={`Agent policy draft ${printable(draftName)} was not found.`} />
      return <LoadForm key={'draft-' + found.name} initialText={found.yaml} />
    }
    if (agentDrafts.status === 'loading') return <LoadState state="loading" message="Reading agent policy draft" />
    return (
      <LoadState
        state="error"
        message={agentDrafts.status === 'unavailable' ? agentDrafts.why.text : agentDrafts.message}
        onRetry={agentDrafts.status === 'error' ? () => agentDrafts.retry() : undefined}
      />
    )
  }
  if (catalogId !== null) {
    if (catalog.status === 'ready') {
      const found = catalog.data.find((item) => item.id === catalogId)
      if (!found) return <LoadState state="error" message={`Catalog policy ${printable(catalogId)} was not found.`} />
      return <LoadForm key={'catalog-' + found.id} initialText={found.yaml} />
    }
    if (catalog.status === 'loading') return <LoadState state="loading" message="Reading the catalog policy" />
    return (
      <LoadState
        state="error"
        message={catalog.status === 'unavailable' ? catalog.why.text : catalog.message}
        onRetry={catalog.status === 'error' ? () => catalog.retry() : undefined}
      />
    )
  }
  if (name !== null) {
    if (kept.status === 'ready') {
      if (copy === null) return <LoadForm key={'kept-' + name} keptText={kept.data.text} />
      return <LoadForm key={'copy-' + name} copy={{ name, text: kept.data.text }} />
    }
    if (kept.status === 'loading') return <LoadState state="loading" message="Reading the kept policy" />
    return (
      <LoadState
        state="error"
        message={kept.status === 'unavailable' ? kept.why.text : kept.message}
        onRetry={kept.status === 'error' ? () => kept.retry() : undefined}
      />
    )
  }
  const tunedYaml =
    state !== null && typeof state === 'object' && 'tunedYaml' in state && typeof state.tunedYaml === 'string'
      ? state.tunedYaml
      : undefined
  if (tunedYaml !== undefined) return <LoadForm key="tuned" initialText={tunedYaml} />
  return search.get('guide') === '1' ? <GuidedSetup initial={suggestedSettings(state)} /> : <LoadForm key="new" />
}
