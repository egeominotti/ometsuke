import { useSearchParams } from 'react-router'
import { usePending } from '@/api/hooks/usePending'
import { StatePanel } from '@/components/StatePanel'
import { useEscapeTo } from './EnforcePage'
import { GuidedSetup } from './GuidedSetup'
import { LoadForm } from './LoadForm'

export function LoadPage() {
  const [search] = useSearchParams()
  const copy = search.get('copy')
  const name = copy ?? search.get('name')
  useEscapeTo('/policies')
  const kept = usePending(['policies', 'kept', name], (c) => c.policies.policy(name ?? ''), name !== null)
  if (name !== null) {
    if (kept.status === 'ready') {
      if (copy === null) return <LoadForm key={'kept-' + name} keptText={kept.data.text} />
      return <LoadForm key={'copy-' + name} copy={{ name, text: kept.data.text }} />
    }
    if (kept.status === 'loading') return <StatePanel state="loading">Reading the kept policy</StatePanel>
    return <StatePanel state="error">{kept.status === 'unavailable' ? kept.why.text : kept.message}</StatePanel>
  }
  return search.get('guide') === '1' ? <GuidedSetup /> : <LoadForm key="new" />
}
