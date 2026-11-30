import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { ProblemError } from '@/api/client'
import { messageOf } from '@/api/hooks/loadable'
import { useClient } from '@/api/provider'
import { ButtonLink } from '@/components/Button'
import { PageHeader } from '@/components/PageHeader'
import { StatePanel } from '@/components/StatePanel'
import { SealedSwitch } from './EnforceDialog'

function isStale(error: unknown) {
  return error instanceof ProblemError && [404, 409].includes(error.problem.status)
}

/** Both reads and confirmations depend on the revision of the proposal the operator opened. */
export function BoundProposal({ name, revision }: { name: string; revision: string }) {
  const client = useClient()
  const [expired, setExpired] = useState(false)
  const valid = revision.trim().length > 0
  const view = useQuery({
    queryKey: ['protection-proposal', name, revision],
    queryFn: () => client.policies.enforcePreview(name, revision),
    enabled: valid && !expired,
    gcTime: 0,
    retry: false,
    refetchOnWindowFocus: false,
  })
  const stale = !valid || expired || isStale(view.error) || (view.data && (!view.data.canEnforce || view.data.name !== name))
  const confirm = async (reason: string, fourEyesApprovalId?: string) => {
    try {
      if (fourEyesApprovalId) await client.policies.switchToEnforce(name, reason, revision, fourEyesApprovalId)
      else await client.policies.switchToEnforce(name, reason, revision)
    } catch (error) {
      if (isStale(error)) setExpired(true)
      throw error
    }
  }
  if (!stale && view.isSuccess) return <SealedSwitch view={view.data} back="/protection" confirmProposal={confirm} />
  return (
    <div className="flex w-full max-w-[680px] flex-col items-start gap-[16px]">
      <PageHeader title="Review enforcement proposal" crumb={{ label: 'Protection mode', to: '/protection' }} />
      {stale ? (
        <StatePanel state="error">This proposal is no longer current. Review the latest monitoring status before taking action.</StatePanel>
      ) : view.isError ? (
        <StatePanel state="error" onRetry={() => void view.refetch()}>
          {messageOf(view.error)}
        </StatePanel>
      ) : (
        <StatePanel state="loading">Checking the proposal against the monitored policy load</StatePanel>
      )}
      <ButtonLink href="/protection" variant="outline">
        Return to protection
      </ButtonLink>
    </div>
  )
}
