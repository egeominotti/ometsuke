import type { AssistSection } from '@/api/client'
import { AppLink } from '@/components/AppLink'

export function AssistLink({ section, entry }: { section: AssistSection; entry?: string }) {
  const query = new URLSearchParams({ section })
  if (entry) query.set('entry_id', entry)
  const policy = section === 'policies'
  if (policy) query.set('draft', '1')
  return <AppLink href={'/assist?' + query.toString()}>{policy ? 'Suggest a watch policy' : 'Ask assistant'}</AppLink>
}
