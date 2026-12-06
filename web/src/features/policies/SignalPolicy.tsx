import { useQuery } from '@tanstack/react-query'
import { useClient } from '@/api/provider'
import { messageOf } from '@/api/hooks/loadable'
import { AppLink } from '@/components/AppLink'
import { PageHeader } from '@/components/PageHeader'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { LoadForm } from './LoadForm'

const CRUMB = { label: 'Policies', to: '/policies' }

export function SignalPolicy({ id }: { id: string }) {
  const client = useClient()
  const view = useQuery({ queryKey: ['response-policy', id], queryFn: () => client.threats(), gcTime: 0, refetchOnMount: 'always', refetchOnWindowFocus: false })
  if (view.isPending) {
    return (
      <div className="flex w-full max-w-[680px] flex-col gap-[16px]">
        <PageHeader seal={<SectionSeal icon="enforce" size={32} />} title="Load a policy in watch mode" crumb={CRUMB} />
        <StatePanel state="loading">Checking the current signal and response policy</StatePanel>
      </div>
    )
  }
  if (view.isError) {
    return (
      <div className="flex w-full max-w-[680px] flex-col gap-[16px]">
        <PageHeader seal={<SectionSeal icon="enforce" size={32} />} title="Load a policy in watch mode" crumb={CRUMB} />
        <StatePanel state="error" onRetry={() => void view.refetch()}>{messageOf(view.error)}</StatePanel>
        <AppLink href="/threats">Return to threat signals</AppLink>
      </div>
    )
  }
  const draft = view.data.signals.find((signal) => signal.id === id)?.response_policy
  if (!draft) {
    return (
      <div className="flex w-full max-w-[680px] flex-col items-start gap-[16px]">
        <PageHeader seal={<SectionSeal icon="enforce" size={32} />} title="Load a policy in watch mode" crumb={CRUMB} />
        <StatePanel state="empty">A response policy is no longer available for this finding in the current sample.</StatePanel>
        <AppLink href="/threats">Return to threat signals</AppLink>
      </div>
    )
  }
  return <LoadForm key={draft.text} keptText={draft.text} />
}
