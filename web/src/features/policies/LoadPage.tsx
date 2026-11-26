import { printable } from '@/domain/ids'
import { type WatchSettings, watchPathProblem } from '@/domain/watchPolicy'
import { useLocation, useSearchParams } from 'react-router'
import { usePending } from '@/api/hooks/usePending'
import { StatePanel } from '@/components/StatePanel'
import { useEscapeTo } from './EnforcePage'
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
  const name = copy ?? search.get('name')
  useEscapeTo('/policies')
  const kept = usePending(['policies', 'kept', name], (c) => c.policies.policy(name ?? ''), signal === null && name !== null)
  if (signal !== null) return <SignalPolicy key={signal} id={signal} />
  if (name !== null) {
    if (kept.status === 'ready') {
      if (copy === null) return <LoadForm key={'kept-' + name} keptText={kept.data.text} />
      return <LoadForm key={'copy-' + name} copy={{ name, text: kept.data.text }} />
    }
    if (kept.status === 'loading') return <StatePanel state="loading">Reading the kept policy</StatePanel>
    return <StatePanel state="error">{kept.status === 'unavailable' ? kept.why.text : kept.message}</StatePanel>
  }
  return search.get('guide') === '1' ? <GuidedSetup initial={suggestedSettings(state)} /> : <LoadForm key="new" />
}
