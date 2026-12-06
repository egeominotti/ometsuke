import { useId, useRef, useState } from 'react'
import { ProblemError } from '@/api/client'
import { OPEN_THE_LINK, messageOf } from '@/api/hooks/loadable'
import { useAuthIdentity } from '@/api/hooks/useAuthIdentity'
import { useOperatorAccess } from '@/api/hooks/useOperatorAccess'
import { AppLink } from '@/components/AppLink'
import { Button } from '@/components/Button'
import { Field, TextArea, TextInput } from '@/components/Field'
import { StatePanel } from '@/components/StatePanel'
import { printable } from '@/domain/ids'
import type { AutonomyView } from './AutonomyStatus'
import { useAutonomyChange } from './useAutonomyChange'

/** A form belongs to one executable. Any changed revision requires review before a new submission. */
export function ApproveTarget({
  view,
  path,
  reload,
  onApproved,
}: {
  view: AutonomyView
  path: string
  reload: () => Promise<string>
  onApproved?: (message: string) => void
}) {
  const access = useOperatorAccess()
  const auth = useAuthIdentity()
  const change = useAutonomyChange()
  const id = useId()
  const [typed, setTyped] = useState('')
  const [reason, setReason] = useState('')
  const [fourEyesId, setFourEyesId] = useState('')
  const [base, setBase] = useState(view.revision)
  const [failure, setFailure] = useState('')
  const [expired, setExpired] = useState(false)
  const [busy, setBusy] = useState(false)
  const locked = useRef(false)
  const stale = expired || base !== view.revision
  const connected = view.agent_connected && view.operator_available
  const needsFourEyes = auth.identity.require_four_eyes === true
  const viewerBlocked = auth.authenticated && !auth.canOperate
  const canOperate = access.data === true && !viewerBlocked
  const ready =
    !busy && !stale && canOperate && connected && !!view.scope && !!path && typed === path && !!reason.trim() && (!needsFourEyes || !!fourEyesId.trim())

  async function submit() {
    if (!ready || !canOperate || locked.current) return
    locked.current = true
    setBusy(true)
    setFailure('')
    try {
      await change(
        {
          action: 'approve',
          revision: base,
          scope: view.scope,
          confirm_scope: view.scope,
          target: path,
          confirm_target: typed,
          reason: reason.trim(),
        },
        fourEyesId.trim() || undefined,
      )
      setTyped('')
      setReason('')
      setFourEyesId('')
      onApproved?.(`Approved connection blocking for ${printable(path)}.`)
    } catch (cause) {
      setFailure(printable(cause instanceof ProblemError && cause.problem.detail ? cause.problem.detail : messageOf(cause)))
      if (cause instanceof ProblemError && cause.problem.status === 409) setExpired(true)
      if (cause instanceof ProblemError && cause.problem.status === 403) void access.refetch()
    } finally {
      locked.current = false
      setBusy(false)
    }
  }
  async function reread() {
    if (locked.current) return
    locked.current = true
    setBusy(true)
    try {
      setBase(await reload())
      setTyped('')
      setReason('')
      setFourEyesId('')
      setExpired(false)
      setFailure('')
    } catch (error) {
      setFailure(messageOf(error))
    } finally {
      setBusy(false)
      locked.current = false
    }
  }
  return (
    <div className="flex max-w-[720px] flex-col items-start gap-[12px]">
      <p className="m-0">
        Approval will block future socket connections from <strong className="font-mono text-code wrap-anywhere">{printable(path)}</strong>,
        including connections to local services. The rule applies to any program that runs at that path.
      </p>
      {access.isPending ? (
        <p role="status" className="m-0">
          Checking operator access…
        </p>
      ) : access.isError ? (
        <StatePanel state="error" onRetry={() => void access.refetch()}>
          {messageOf(access.error)}
        </StatePanel>
      ) : viewerBlocked ? (
        <p className="m-0 text-ink-muted">
          {`Approving executable enforcement requires the operator or admin role (current role: ${printable(auth.identity.role)}).`}
        </p>
      ) : !access.data ? (
        <p className="m-0">{OPEN_THE_LINK}</p>
      ) : (
        <>
          <Field label="Type the full executable path to confirm" htmlFor={id + '-path'} className="w-full">
            <TextInput
              id={id + '-path'}
              mono
              className="w-full"
              value={typed}
              autoComplete="off"
              spellCheck={false}
              maxLength={255}
              disabled={busy || stale}
              onChange={(e) => setTyped(e.target.value)}
            />
          </Field>
          <Field label="Reason for approving this block" htmlFor={id + '-reason'} className="w-full">
            <TextArea
              id={id + '-reason'}
              value={reason}
              rows={2}
              maxLength={2000}
              disabled={busy || stale}
              onChange={(e) => setReason(e.target.value)}
            />
          </Field>
          {needsFourEyes && (
            <Field label="Four-Eyes cosigned approval ID (required)" htmlFor={id + '-four-eyes'} className="w-full">
              <TextInput
                id={id + '-four-eyes'}
                mono
                className="w-full"
                placeholder="seal-..."
                autoComplete="off"
                value={fourEyesId}
                disabled={busy || stale}
                onChange={(e) => setFourEyesId(e.target.value)}
              />
              <span className="font-mono text-caption text-ink-muted">
                {`Required subject: kind=policy-enforce · subject=${printable(path)} — `}
                <AppLink href={`/governance?${new URLSearchParams({ tab: 'four-eyes', kind: 'policy-enforce', subject: path }).toString()}`}>
                  Open Four-Eyes console
                </AppLink>
              </span>
            </Field>
          )}
          {!connected && (
            <p role="status" className="m-0 text-warning">
              Approval requires a connected agent and a configured operator.
            </p>
          )}
          <Button variant="primary" disabled={!ready} onClick={() => void submit()}>
            Approve connection blocking
          </Button>
        </>
      )}
      {busy && (
        <p role="status" className="m-0">
          Checking the executable and its policy load…
        </p>
      )}
      {failure && (
        <p role="alert" className="m-0 text-danger">
          {failure}
        </p>
      )}
      {stale && (
        <>
          <p className="m-0">Review the latest proposal before confirming this executable.</p>
          <Button variant="outline" disabled={busy} onClick={() => void reread()}>
            Reload proposal
          </Button>
        </>
      )}
    </div>
  )
}
