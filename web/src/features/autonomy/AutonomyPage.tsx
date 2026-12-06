import { useRef, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { ProblemError } from '@/api/client'
import { OPEN_THE_LINK, messageOf } from '@/api/hooks/loadable'
import { useAuthIdentity } from '@/api/hooks/useAuthIdentity'
import { useOperatorAccess } from '@/api/hooks/useOperatorAccess'
import { useClient } from '@/api/provider'
import { AppLink } from '@/components/AppLink'
import { Button } from '@/components/Button'
import { Field, TextArea, TextInput } from '@/components/Field'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { printable } from '@/domain/ids'
import { AutonomyStatus, type AutonomyView } from './AutonomyStatus'

import { autonomyKey, useAutonomyChange } from './useAutonomyChange'
function Controls({ view, reload }: { view: AutonomyView; reload: () => Promise<{ isSuccess: boolean; error?: unknown }> }) {
  const change = useAutonomyChange()
  const access = useOperatorAccess()
  const auth = useAuthIdentity()
  const [scope, setScope] = useState('')
  const [typed, setTyped] = useState('')
  const [reason, setReason] = useState('')
  const [base, setBase] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [confirmation, setConfirmation] = useState('')
  const [conflict, setConflict] = useState(false)
  const locked = useRef(false)
  const off = view.state === 'off'
  const directory = off ? scope : view.scope
  const viewerBlocked = auth.authenticated && !auth.canOperate
  const canOperate = access.data === true && !viewerBlocked
  const stale = conflict || (!!base && base !== view.revision)
  const ready = !!directory && typed === directory && !!reason.trim() && !busy && !stale && canOperate && (!off || (view.agent_connected && view.operator_available))
  function clear() { setScope(''); setTyped(''); setReason(''); setBase(''); setError(''); setConflict(false) }
  function edit(set: (value: string) => void, value: string) { if (!base) setBase(view.revision); setConfirmation(''); set(value) }
  async function submit() {
    if (!ready || !canOperate || locked.current) return
    locked.current = true
    setBusy(true)
    setError('')
    setConfirmation('')
    try {
      await change({ action: off ? 'arm' : 'disarm', revision: view.revision, scope: directory, confirm_scope: typed, reason: reason.trim() })
      clear()
      setConfirmation(off ? `Started monitored investigation for ${printable(directory)}.` : 'Revoked the directory delegation.')
    } catch (cause) {
      setError(printable(cause instanceof ProblemError && cause.problem.detail ? cause.problem.detail : messageOf(cause)))
      if (cause instanceof ProblemError && cause.problem.status === 403) void access.refetch()
      if (cause instanceof ProblemError && cause.problem.status === 409) setConflict(true)
      void reload()
    } finally {
      locked.current = false
      setBusy(false)
    }
  }
  return <Panel as="section" aria-label="Directory delegation" className="flex max-w-[740px] flex-col items-start gap-[16px] p-[20px]">
    <h2 className="m-0 text-subtitle">{off ? 'Set up monitored investigation' : 'Revoke the directory delegation'}</h2>
    {off ? <>
      <p className="m-0">Choose a temporary directory reserved for programs that should never open socket connections. Ometsuke investigates new executables in this directory and its subdirectories.</p>
      <p className="m-0">When a newly observed process makes a TCP connection, Ometsuke tests a rule for that executable in monitor mode. A new match and a cited AI assessment can open a proposal. An operator must approve the exact executable before Ometsuke blocks any connection.</p>
      <p className="m-0 font-semibold">Approving a block can interrupt legitimate access to network services and local sockets from that executable path.</p>
    </> : <p className="m-0">Revocation stops new investigations and requests removal of the monitoring and enforcement policies owned by this delegation. Check the status above for verified cleanup.</p>}
    {access.isPending ? <p role="status" className="m-0">Checking operator access…</p>
      : access.isError ? <StatePanel state="error" onRetry={() => void access.refetch()}>{messageOf(access.error)}</StatePanel>
        : viewerBlocked ? <p className="m-0 text-ink-muted">{`Changing autonomous investigation requires the operator or admin role (current role: ${printable(auth.identity.role)}).`}</p>
        : !access.data ? <p className="m-0">{OPEN_THE_LINK}</p> : <>
          {off && <Field label="Directory to protect" htmlFor="au-scope" className="w-full">
            <TextInput id="au-scope" maxLength={254} mono className="w-full" value={scope} aria-describedby="au-hint" spellCheck={false} autoComplete="off" disabled={busy} onChange={(e) => edit(setScope, e.target.value)} />
            <span id="au-hint" className="text-caption text-ink-muted">Use an absolute directory under /tmp, /var/tmp or /dev/shm.</span>
          </Field>}
          <Field label="Type the directory again to confirm" htmlFor="au-confirm" className="w-full">
            <TextInput id="au-confirm" maxLength={254} mono className="w-full" value={typed} spellCheck={false} autoComplete="off" disabled={busy} onChange={(e) => edit(setTyped, e.target.value)} />
          </Field>
          <Field label={off ? 'Reason for this delegation' : 'Reason for revocation'} htmlFor="au-reason" className="w-full">
            <TextArea id="au-reason" rows={2} maxLength={2000} value={reason} disabled={busy} onChange={(e) => edit(setReason, e.target.value)} />
          </Field>
          {off && !view.agent_connected && <p role="status" className="m-0 text-warning">Connect to Tetragon before starting the investigation.</p>}
          {off && !view.operator_available && <p role="status" className="m-0 text-warning">Configure an operator name before starting the investigation.</p>}
          <Button variant={off ? 'primary' : 'outline'} disabled={!ready} onClick={() => void submit()}>{off ? 'Start investigation' : 'Revoke delegation'}</Button>
        </>}
    {busy && <p role="status" className="m-0">Updating the delegation…</p>}
    {confirmation && !busy && <p role="status" className="m-0 text-success">{confirmation}</p>}
    {error && <p role="alert" className="m-0 text-danger">{error}</p>}
    {stale && <div className="flex flex-col items-start gap-[8px]">
      <p className="m-0">The delegation changed. Review its current state before confirming.</p>
      <Button variant="outline" disabled={busy} onClick={() => void reload().then((res) => { if (res.isSuccess) clear(); else if (res.error) setError(printable(messageOf(res.error))) })}>Reload current delegation</Button>
    </div>}
  </Panel>
}

export function AutonomyPage() {
  const client = useClient()
  const view = useQuery({
    queryKey: autonomyKey,
    queryFn: () => client.autonomy.read(),
    refetchInterval: (query) => {
      const err = query.state.error
      if (err instanceof ProblemError && err.problem.status < 500) return false
      return 5_000
    },
  })
  return <>
    <PageHeader seal={<SectionSeal icon="enforce" size={32} />} title="Autonomous investigation" crumb={{ label: 'Protection mode', to: '/protection' }}>
      <AppLink href="/audit">Audit log</AppLink>
    </PageHeader>
    {view.isPending && <StatePanel state="loading">Reading investigation status</StatePanel>}
    {view.isError && <StatePanel state="error" onRetry={() => void view.refetch()}>{messageOf(view.error)}</StatePanel>}
    {view.data && <AutonomyStatus view={view.data} reload={async () => {
      const result = await view.refetch({ throwOnError: true })
      if (!result.data) throw new Error('The current investigation is unavailable.')
      return result.data.revision
    }} current={view.data !== undefined} />}
    {view.data && <Controls view={view.data} reload={view.refetch} />}
  </>
}
