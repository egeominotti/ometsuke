import { useRef, useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { ProblemError } from '@/api/client'
import type { components } from '@/api/generated/schema'
import { OPEN_THE_LINK, messageOf } from '@/api/hooks/loadable'
import { useAuthIdentity } from '@/api/hooks/useAuthIdentity'
import { useOperatorAccess } from '@/api/hooks/useOperatorAccess'
import { useClient } from '@/api/provider'
import { AppLink } from '@/components/AppLink'
import { Button, ButtonLink } from '@/components/Button'
import { Field, Select, TextArea, TextInput } from '@/components/Field'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { printable } from '@/domain/ids'
import { policyPath } from '../policies/policyWords'

type View = components['schemas']['ProtectionView']
const KEY = ['protection-mode'] as const
const STATES: Record<View['state'], string> = {
  manual: 'Manual control', armed: 'Automatic monitoring armed', review: 'Proposal awaiting review', paused: 'Monitoring paused',
}

function Status({ view }: { view: View }) {
  return <Panel as="section" aria-label="Current protection mode" className="flex flex-col items-start gap-[12px] p-[20px]">
    <p className="m-0 text-label text-ink-muted uppercase">Current mode</p>
    <h2 className="m-0 text-subtitle">{STATES[view.state]}</h2>
    {view.detail && <p className="m-0 max-w-[80ch]">{printable(view.detail)}</p>}
    {view.policy_name && <AppLink href={policyPath(view.policy_name)}>{printable(view.policy_name)}</AppLink>}
    {view.operator && <p className="m-0 text-caption text-ink-muted">Operator · {printable(view.operator)}</p>}
    {view.reason && <p className="m-0">Recorded reason · {printable(view.reason)}</p>}
    {view.state === 'review' && view.policy_name && view.revision && <ButtonLink variant="outline" href={policyPath(view.policy_name) + '/enforce?' + new URLSearchParams({ protection_revision: view.revision }).toString()}>Review enforcement proposal</ButtonLink>}
  </Panel>
}

function Controls({ view, refresh }: { view: View; refresh: () => Promise<string> }) {
  const client = useClient()
  const queryClient = useQueryClient()
  const access = useOperatorAccess()
  const auth = useAuthIdentity()
  const [selected, setSelected] = useState<View['candidates'][number]>()
  const [typed, setTyped] = useState('')
  const [reason, setReason] = useState('')
  const [baseRevision, setBaseRevision] = useState('')
  const [pending, setPending] = useState(false)
  const [failure, setFailure] = useState('')
  const [confirmation, setConfirmation] = useState('')
  const [conflict, setConflict] = useState(false)
  const busy = useRef(false)
  const dirty = selected !== undefined || typed !== '' || reason !== ''
  const stale = conflict || (dirty && baseRevision !== '' && baseRevision !== view.revision)
  const manual = view.state === 'manual'
  const candidate = view.candidates.find((c) => c.name === selected?.name && c.binding === selected?.binding)
  const policy = manual ? candidate?.name : view.policy_name
  const viewerBlocked = auth.authenticated && !auth.canOperate
  const canOperate = access.data === true && !viewerBlocked
  const valid = !!policy && typed === policy && !!reason.trim() && !pending && !stale && canOperate

  function captureBase() {
    if (baseRevision === '') setBaseRevision(view.revision)
    setConfirmation('')
  }

  async function change() {
    if (!valid || !policy || !canOperate || busy.current) return
    busy.current = true
    setPending(true)
    setFailure('')
    setConfirmation('')
    try {
      const updated = await client.protection.update({
        revision: dirty && baseRevision !== '' ? baseRevision : view.revision,
        mode: manual ? 'automatic' : 'manual',
        policy_name: policy,
        confirm_name: typed,
        reason: reason.trim(),
        ...(manual && candidate && { binding: candidate.binding }),
      })
      await queryClient.cancelQueries({ queryKey: KEY })
      queryClient.setQueryData(KEY, updated)
      setBaseRevision('')
      setTyped('')
      setReason('')
      setSelected(undefined)
      setConflict(false)
      setConfirmation(
        updated.state === 'manual'
          ? 'Returned protection mode to manual control.'
          : `Activated automatic monitoring for ${printable(updated.policy_name || policy)}.`,
      )
      void queryClient.invalidateQueries({ queryKey: ['pending', 'audit'] })
      void queryClient.invalidateQueries({ queryKey: ['pending', 'policies'] })
      void queryClient.invalidateQueries({ queryKey: ['instruments'] })
    } catch (err) {
      setFailure(printable(err instanceof ProblemError && err.problem.detail ? err.problem.detail : messageOf(err)))
      if (err instanceof ProblemError && err.problem.status === 409) setConflict(true)
      if (err instanceof ProblemError && err.problem.status === 403) void access.refetch()
    } finally {
      busy.current = false
      setPending(false)
    }
  }

  async function reread() {
    if (busy.current) return
    busy.current = true
    setPending(true)
    try {
      const nextRevision = await refresh()
      setBaseRevision(selected !== undefined ? nextRevision : '')
      setTyped('')
      setReason('')
      setConflict(false)
      setFailure('')
      setConfirmation('')
    } catch (err) {
      setFailure(printable(messageOf(err)))
    } finally {
      busy.current = false
      setPending(false)
    }
  }

  return <Panel as="section" aria-label="Protection profile" className="flex max-w-[720px] flex-col items-start gap-[16px] p-[20px]">
    <h2 className="m-0 text-subtitle">{manual ? 'Set up automatic monitoring' : 'Stop automatic monitoring'}</h2>
    <p className="m-0">{manual
      ? 'Choose a policy already proven in watch mode. When the policy records a new intervention it would have taken, a proposal opens for operator review. Enforcement requires separate confirmation.'
      : 'Return the monitoring profile to manual control. Review changes to the kernel policy on its own policy page.'}</p>
    {view.trigger && <div><p className="m-0 text-label text-ink-muted uppercase">Trigger</p><p className="m-0">{printable(view.trigger)}</p></div>}
    {access.isPending ? <p role="status" className="m-0">Checking operator access…</p>
      : access.isError ? <StatePanel state="error" onRetry={() => void access.refetch()}>{messageOf(access.error)}</StatePanel>
      : viewerBlocked ? <p className="m-0 text-ink-muted">{`Changing protection mode requires the operator or admin role (current role: ${printable(auth.identity.role)}).`}</p>
      : !access.data ? <p className="m-0">{OPEN_THE_LINK}</p>
      : manual && !view.candidates.length ? <div><p className="m-0">No monitored policy is currently eligible. Review its saved definition, active load and proof on the Policies page.</p><AppLink href="/policies">Review policies</AppLink></div>
      : <>
        {manual && <Field htmlFor="profile-policy" label="Monitored policy" className="w-full">
          <Select id="profile-policy" value={candidate?.name ?? ''} disabled={pending} onChange={(event) => {
            const next = view.candidates.find((c) => c.name === event.target.value)
            setSelected(next)
            setTyped('')
            setReason('')
            setFailure('')
            setConfirmation('')
            setBaseRevision(next ? view.revision : '')
          }}>
            <option value="">Select a policy</option>
            {view.candidates.map((item) => <option key={item.name} value={item.name}>{printable(item.name)}</option>)}
          </Select>
        </Field>}
        {manual && selected && !candidate && <p className="m-0 text-warning" role="status">The selected policy load changed. Select its current load and review its scope again.</p>}
        {candidate && <div className="flex flex-col items-start gap-[8px]">
          <div><p className="m-0 text-label text-ink-muted uppercase">Policy scope</p><p className="m-0">{printable(candidate.scope)}</p></div>
          <div><p className="m-0 text-label text-ink-muted uppercase">Proposed enforcement effect</p><p className="m-0">{printable(candidate.effect)}</p></div>
          <AppLink href={policyPath(candidate.name)} target="_blank" rel="noopener noreferrer">Review saved policy</AppLink>
        </div>}
        {policy && <>
          <Field htmlFor="profile-confirm" label="Type the policy name to confirm" className="w-full">
            <TextInput id="profile-confirm" mono value={typed} autoComplete="off" spellCheck={false} placeholder={printable(policy)} disabled={pending} onChange={(event) => { captureBase(); setTyped(event.target.value) }} />
          </Field>
          <Field htmlFor="profile-reason" label="Reason for this change" className="w-full">
            <TextArea id="profile-reason" rows={2} value={reason} disabled={pending} onChange={(event) => { captureBase(); setReason(event.target.value) }} />
          </Field>
        </>}
        <Button variant={manual ? 'primary' : 'outline'} disabled={!valid} onClick={() => void change()}>{manual ? 'Activate automatic monitoring' : 'Return to manual control'}</Button>
        {pending && <p role="status" className="m-0">Saving protection mode…</p>}
        {confirmation && !pending && <p role="status" className="m-0 text-success">{confirmation}</p>}
      </>}
    {failure && <p role="alert" className="m-0 text-danger">{failure}</p>}
    {stale && (
      <div className="flex flex-col items-start gap-[8px]">
        <p role="status" className="m-0 text-warning">Protection status changed on the server while you were editing. Reload before submitting.</p>
        <Button variant="outline" disabled={pending} onClick={() => void reread()}>Reload protection status</Button>
      </div>
    )}
  </Panel>
}

export function ProtectionPage() {
  const client = useClient()
  const view = useQuery({
    queryKey: KEY,
    queryFn: () => client.protection.read(),
    refetchInterval: (query) => {
      const err = query.state.error
      if (err instanceof ProblemError && err.problem.status < 500) return false
      return 5_000
    },
  })
  async function reload() {
    const result = await view.refetch({ throwOnError: true })
    if (!result.data) throw new Error('Protection status is unavailable.')
    return result.data.revision
  }
  return <>
    <PageHeader seal={<SectionSeal icon="enforce" size={32} />} title="Protection mode" crumb={{ label: 'Policies', to: '/policies' }}>
      <AppLink href="/protection/egress">Workload egress</AppLink>
      <AppLink href="/protection/autonomous">Autonomous investigation</AppLink>
      <AppLink href="/threats">Threat signals</AppLink>
    </PageHeader>
    {view.isPending && <StatePanel state="loading">Reading protection mode</StatePanel>}
    {view.isError && <StatePanel state="error" onRetry={() => void view.refetch()}>{messageOf(view.error)}</StatePanel>}
    {view.data && <><Status view={view.data} /><Controls view={view.data} refresh={reload} /></>}
  </>
}
