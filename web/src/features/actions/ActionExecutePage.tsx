import { useQueryClient } from '@tanstack/react-query'
import { type FormEvent, useRef, useState } from 'react'
import { useSearchParams } from 'react-router'
import type { components } from '@/api/generated/schema'
import { fleetAdminApi } from '@/api/fleetAdmin'
import { OPEN_THE_LINK, messageOf } from '@/api/hooks/loadable'
import { useAuthIdentity } from '@/api/hooks/useAuthIdentity'
import { useOperatorAccess } from '@/api/hooks/useOperatorAccess'
import { useActiveNode } from '@/api/nodeScope'
import { useClient } from '@/api/provider'
import { AppLink } from '@/components/AppLink'
import { Button, ButtonLink } from '@/components/Button'
import { Field, Select, TextArea, TextInput } from '@/components/Field'
import { Notice } from '@/components/Notice'
import { Panel } from '@/components/Panel'
import { Seal } from '@/components/Seal'
import { SealAlert, SealStatus } from '@/components/SealStatus'
import { SectionSeal } from '@/components/SectionSeal'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { useEscapeTo } from '@/features/policies/EnforcePage'
import { ActionOutcome } from './ActionOutcome'

type S = components['schemas']
type ActionKind = S['ActionKind']

const CONTAINER_HEX = /^[a-f0-9]{12,64}$/iu

function actionEffect(kind: ActionKind, targetNode: string): string {
  const host = targetNode !== '' ? `on remote node ${printable(targetNode)}` : 'on this host'
  if (kind === 'freeze-process') return `Pauses the target PID ${host} via SIGSTOP without killing it, preserving RAM and /proc state for DFIR inspection.`
  if (kind === 'kill-process') return `Sends SIGKILL to the target PID ${host}. PID 0, PID 1 and Ometsuke itself are refused.`
  if (kind === 'pause-container') return `Suspends all processes inside the target container ${host} via Docker or containerd.`
  return `Disconnects the target container ${host} from attached Docker networks without killing its processes.`
}

const KINDS: { value: ActionKind; label: string }[] = [
  { value: 'freeze-process', label: 'Freeze process (forensic SIGSTOP)' },
  { value: 'kill-process', label: 'Terminate process (SIGKILL)' },
  { value: 'pause-container', label: 'Pause container' },
  { value: 'isolate-container', label: 'Isolate container network' },
]

function parseKind(raw: string | null): ActionKind {
  if (raw === 'freeze-process' || raw === 'pause-container' || raw === 'isolate-container') return raw
  return 'kill-process'
}

/** Sealed E-7 response action dialog: explicit human confirmation and audit recording. */
export function ActionExecutePage() {
  const [params] = useSearchParams()
  const client = useClient()
  const cache = useQueryClient()
  const access = useOperatorAccess()
  const auth = useAuthIdentity()
  const activeNode = useActiveNode()

  const initialCase = params.get('case_id') ?? ''
  const initialPid = params.get('pid') ?? ''
  const initialContainer = params.get('container') ?? ''
  const targetNode = (params.get('node') ?? activeNode ?? '').trim()
  const backTo = initialCase
    ? `/decisions/${encodeURIComponent(initialCase)}`
    : initialContainer
      ? `/tree/${encodeURIComponent(initialContainer)}`
      : '/decisions'
  useEscapeTo(backTo)

  const [kind, setKind] = useState<ActionKind>(() => parseKind(params.get('kind')))
  const [pid, setPid] = useState(initialPid)
  const [containerId, setContainerId] = useState(initialContainer)
  const [confirmText, setConfirmText] = useState('')
  const [reason, setReason] = useState('')
  const [fourEyesId, setFourEyesId] = useState('')
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')
  const [outcome, setOutcome] = useState<S['ActionExecuteOutcome']>()
  const confirmRef = useRef<HTMLInputElement>(null)
  const reasonRef = useRef<HTMLTextAreaElement>(null)

  const isPIDAction = kind === 'kill-process' || kind === 'freeze-process'
  const targetValue = isPIDAction ? pid.trim() : containerId.trim()
  const allowed = access.data === true && auth.canOperate
  const locked = !allowed || busy

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (locked) return
    setProblem('')
    if (isPIDAction) {
      const parsed = Number(targetValue)
      if (!/^\d+$/.test(targetValue) || !Number.isSafeInteger(parsed) || parsed < 2) {
        setProblem('Enter a valid integer PID >= 2 (PID 0 and PID 1 are refused).')
        return
      }
    } else if (!CONTAINER_HEX.test(targetValue)) {
      setProblem('Enter a valid 12 to 64 character hexadecimal container ID.')
      return
    }
    if (confirmText.trim() !== targetValue) {
      setProblem(`Type "${targetValue}" to confirm this response action.`)
      confirmRef.current?.focus()
      return
    }
    if (reason.trim() === '') {
      setProblem('Enter a reason for the audit log before sealing this action.')
      reasonRef.current?.focus()
      return
    }
    const body: S['ActionExecuteRequest'] = {
      kind,
      reason: reason.trim(),
      ...(initialCase !== '' ? { case_id: initialCase } : {}),
      ...(isPIDAction ? { pid: Number(targetValue) } : { container_id: targetValue }),
      ...(fourEyesId.trim() !== '' ? { four_eyes_approval_id: fourEyesId.trim() } : {}),
    }
    setBusy(true)
    try {
      const result = targetNode !== '' ? await fleetAdminApi.executeRemoteAction(targetNode, body) : await client.actions.execute(body)
      setOutcome(result)
      void cache.invalidateQueries({ queryKey: ['pending', 'audit'] })
      void cache.invalidateQueries({ queryKey: ['memory'] })
      void cache.invalidateQueries({ queryKey: ['kernel'] })
      void cache.invalidateQueries({ queryKey: ['pending', 'desk'] })
    } catch (failure) {
      setProblem(messageOf(failure))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Panel
      as="section"
      ticks
      aria-label="Execute response action"
      aria-busy={busy ? true : undefined}
      className="mx-auto flex w-full max-w-[680px] flex-col gap-[16px] p-[24px]"
    >
      <div className="flex items-start gap-[16px]">
        <SectionSeal icon="enforce" size={32} />
        <div className="flex grow flex-col gap-[4px]">
          <AppLink href={backTo} className="text-caption">
            Back
          </AppLink>
          <h1 className="m-0 font-display text-title font-medium">Execute response action</h1>
          <p className="m-0 text-ink-muted">{actionEffect(kind, targetNode)}</p>
        </div>
        <Seal verdict={outcome ? 'approved' : 'owed'} size={64} className="shrink-0" />
      </div>

      {(initialCase !== '' || targetNode !== '') && (
        <div className="flex flex-wrap items-center gap-[8px] text-caption text-ink-muted">
          {targetNode !== '' && <Tag tone="live">{`Remote node: ${printable(targetNode)}`}</Tag>}
          {initialCase !== '' && (
            <>
              <span className="text-label uppercase">Linked case</span>
              <span className="font-mono text-code-sm text-ink">{printable(initialCase)}</span>
            </>
          )}
        </div>
      )}

      <Notice title="Explicit human seal required">
        Nothing executes automatically. Confirm the exact target below and state why this containment step is warranted; the action and your
        identity are recorded in the audit log.
      </Notice>

      {auth.authenticated && !auth.canOperate && (
        <p className="m-0 text-warning">
          Executing response actions requires the operator or admin role (current role: {auth.identity.role}).
        </p>
      )}
      {!auth.authenticated && access.data === false && (
        <p className="m-0 text-ink-muted">To execute a response action, use operator access. {OPEN_THE_LINK}</p>
      )}

      {outcome ? (
        <ActionOutcome
          outcome={outcome}
          targetNode={targetNode}
          backTo={backTo}
          onReset={() => {
            setOutcome(undefined)
            setConfirmText('')
            setReason('')
            setFourEyesId('')
            setProblem('')
          }}
        />
      ) : (
        <form noValidate onSubmit={(e) => void submit(e)} className="flex flex-col gap-[14px]">
          <fieldset disabled={locked} className="m-0 flex flex-col gap-[14px] border-0 p-0">
            <Field htmlFor="action-kind" label="Action">
              <Select
                id="action-kind"
                value={kind}
                onChange={(e) => {
                  setKind(e.currentTarget.value as ActionKind)
                  setConfirmText('')
                  setProblem('')
                }}
              >
                {KINDS.map((item) => (
                  <option key={item.value} value={item.value}>
                    {item.label}
                  </option>
                ))}
              </Select>
            </Field>
            {isPIDAction ? (
              <Field htmlFor="action-pid" label="Target PID">
                <TextInput
                  id="action-pid"
                  mono
                  type="number"
                  min={2}
                  step={1}
                  value={pid}
                  onChange={(e) => setPid(e.currentTarget.value)}
                  required
                />
              </Field>
            ) : (
              <Field htmlFor="action-container" label="Target container ID">
                <TextInput
                  id="action-container"
                  mono
                  value={containerId}
                  onChange={(e) => setContainerId(e.currentTarget.value)}
                  required
                />
              </Field>
            )}
            <Field
              htmlFor="action-confirm"
              label={targetValue ? `Type ${printable(targetValue)} to confirm` : 'Type the target to confirm'}
            >
              <TextInput
                id="action-confirm"
                ref={confirmRef}
                mono
                autoComplete="off"
                value={confirmText}
                onChange={(e) => setConfirmText(e.currentTarget.value)}
                required
              />
            </Field>
            <Field htmlFor="action-reason" label="Reason, kept in the audit log">
              <TextArea
                id="action-reason"
                ref={reasonRef}
                rows={3}
                value={reason}
                onChange={(e) => setReason(e.currentTarget.value)}
                required
              />
            </Field>
            {auth.identity.require_four_eyes && (
              <Field htmlFor="action-four-eyes" label="Four-Eyes cosigned approval ID (required)">
                <TextInput
                  id="action-four-eyes"
                  mono
                  placeholder="seal-..."
                  autoComplete="off"
                  value={fourEyesId}
                  onChange={(e) => setFourEyesId(e.currentTarget.value)}
                  required
                />
                <span className="font-mono text-caption text-ink-muted">
                  {`Required subject: kind=action-execute · subject=${kind}:${targetValue || '<target>'} · node=${targetNode || '(local)'} — `}
                  <AppLink href="/governance?tab=four-eyes">Open Four-Eyes console</AppLink>
                </span>
              </Field>
            )}
          </fieldset>
          {problem && <SealAlert message={problem} />}
          <div className="flex flex-wrap gap-[8px]">
            <Button type="submit" variant={allowed ? 'primary' : 'outline'} seal="approved" disabled={locked}>
              Seal and execute
            </Button>
            <ButtonLink variant="outline" href={backTo}>
              Cancel
            </ButtonLink>
          </div>
          <SealStatus busy={busy} />
        </form>
      )}
    </Panel>
  )
}
