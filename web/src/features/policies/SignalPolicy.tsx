import { useQuery } from '@tanstack/react-query'
import { useClient } from '@/api/provider'
import { messageOf } from '@/api/hooks/loadable'
import { AppLink } from '@/components/AppLink'
import { StatePanel } from '@/components/StatePanel'
import { LoadForm } from './LoadForm'

export function SignalPolicy({ id }: { id: string }) {
  const client = useClient()
  const view = useQuery({ queryKey: ['response-policy', id], queryFn: () => client.threats(), gcTime: 0, refetchOnMount: 'always', refetchOnWindowFocus: false })
  if (view.isPending) return <StatePanel state="loading">Checking the current signal and response policy</StatePanel>
  if (view.isError) return <StatePanel state="error" onRetry={() => void view.refetch()}>{messageOf(view.error)}</StatePanel>
  const draft = view.data.signals.find((signal) => signal.id === id)?.response_policy
  if (!draft) return <div className="flex flex-col items-start gap-[12px]">
    <StatePanel state="empty">A response policy is no longer available for this finding in the current sample.</StatePanel>
    <AppLink href="/threats">Return to threat signals</AppLink>
  </div>
  return <LoadForm key={draft.text} keptText={draft.text} />
}
