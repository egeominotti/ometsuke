import { useRef, useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { ProblemError } from '@/api/client'
import { messageOf } from '@/api/hooks/loadable'
import { useAuthIdentity } from '@/api/hooks/useAuthIdentity'
import { OPERATOR_ACCESS } from '@/api/hooks/useOperatorAccess'
import { useClient } from '@/api/provider'
import { AppLink } from '@/components/AppLink'
import { Button } from '@/components/Button'
import { Field, TextArea, TextInput } from '@/components/Field'
import { Panel } from '@/components/Panel'
import { useCopy } from '@/components/useCopy'
import { printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'
import { RuleEditor, type DraftRule } from './RuleEditor'
import { code, panel, row, type Change, type View } from './review'

type Action = Change['action']
const OPEN = {
  save: 'Edit allowlist',
  observe: 'Review observation',
  trial: 'Review trial',
  confirm: 'Review confirmation',
  restore: 'Review restore',
}
const SUBMIT = {
  save: 'Save allowlist',
  observe: 'Apply in observation',
  trial: 'Start 60-second trial',
  confirm: 'Keep enforcement',
  restore: 'Restore observation',
}
const EFFECT = {
  save: 'Save the candidate for review. Active enforcement changes only after a separate approval.',
  observe: 'Attach observation to this workload and evaluate the saved pairs on new outbound TCP connects.',
  trial:
    'For 60 seconds, connections outside the saved allowlist will be refused. At expiry the previous approved policy resumes, or the workload returns to observation.',
  confirm: 'Keep this exact trial revision active for this workload generation. Enforcement survives the Ometsuke process stopping.',
  restore: 'Return this workload to observation and release egress restrictions imposed by this policy.',
}

const inputUTC = (at?: string) => (at ? new Date(at).toISOString().slice(0, -1) : '')
const shQuote = (value: string) => `'${value.replace(/'/g, "'\\''")}'`

function readRule(draft: DraftRule, original?: string) {
  const expiry = draft.expiry === inputUTC(original) ? original : draft.expiry && new Date(draft.expiry + 'Z').toISOString()
  return { address: draft.address.trim(), port: Number(draft.port), ...(expiry && { expires_at: expiry }) }
}

function actions(view: View, now: Date): Action[] {
  const { status } = view
  return view.actions.filter((action) => {
    if (action === 'confirm') return !!status.deadline && Date.parse(status.deadline) > now.getTime()
    if (status.mode === 'observe') {
      if (action === 'restore') return false
      if (action === 'observe') return view.coverage !== 'complete' || status.revision !== view.policy_revision
    }
    return action !== 'save' || status.mode !== 'trial'
  })
}

interface Props {
  view: View
  refresh: () => Promise<unknown>
  writable: boolean
  message: string
}

export function Allowlist({ view, refresh, writable, message }: Props) {
  const client = useClient()
  const cache = useQueryClient()
  const auth = useAuthIdentity()
  const copyRestore = useCopy()
  const [action, setAction] = useState<Action>()
  const [typed, setTyped] = useState('')
  const [reason, setReason] = useState('')
  const [fourEyesId, setFourEyesId] = useState('')
  const [rules, setRules] = useState<DraftRule[]>([])
  const [pending, setPending] = useState(false)
  const [failure, setFailure] = useState('')
  const [conflict, setConflict] = useState(false)
  const lock = useRef(false)
  const last = useRef<{ signature: string; id: string } | undefined>(undefined)
  const target = view.target
  if (!target) return null
  const available = actions(view, client.now())
  const editing = writable && action && available.includes(action) ? action : undefined
  const needsName = editing !== 'save'
  const needsFourEyes = (editing === 'trial' || editing === 'confirm') && auth.identity.require_four_eyes === true
  const rulesReady =
    rules.length > 0 &&
    rules.every(
      (r) =>
        r.address.trim() &&
        Number.isInteger(+r.port) &&
        +r.port > 0 &&
        +r.port <= 65535 &&
        (!r.expiry || Number.isFinite(Date.parse(r.expiry + 'Z'))),
    )
  const valid =
    !pending &&
    !!editing &&
    reason.trim() !== '' &&
    (!needsName || typed === target.name) &&
    (!needsFourEyes || fourEyesId.trim() !== '') &&
    (editing !== 'save' || rulesReady)
  function open(next?: Action) {
    setAction(next)
    setTyped('')
    setReason('')
    setFourEyesId('')
    setFailure('')
    setRules(view.rules.map((r, i) => ({ id: String(i), address: r.address, port: String(r.port), expiry: inputUTC(r.expires_at) })))
    last.current = undefined
  }
  async function submit() {
    if (!valid || !editing || !target || lock.current || !actions(view, client.now()).includes(editing)) return
    const fields = {
      key: target.key,
      generation: target.generation,
      revision: view.revision,
      action: editing,
      reason: reason.trim(),
      ...(editing === 'save' && { rules: rules.map((r) => readRule(r, view.rules[Number(r.id)]?.expires_at)) }),
    }
    const signature = JSON.stringify(fields)
    if (last.current?.signature !== signature) last.current = { signature, id: crypto.randomUUID() }
    lock.current = true
    setPending(true)
    setFailure('')
    try {
      const approval = fourEyesId.trim()
      if (approval !== '') await client.egress.update({ ...fields, operation_id: last.current.id }, approval)
      else await client.egress.update({ ...fields, operation_id: last.current.id })
      open()
      await refresh()
      void cache.invalidateQueries({ queryKey: ['pending', 'audit'] })
    } catch (error) {
      if (error instanceof ProblemError && error.problem.status === 409) {
        open()
        setConflict(true)
      } else if (error instanceof ProblemError && error.problem.status === 403) {
        void cache.invalidateQueries({ queryKey: OPERATOR_ACCESS })
      }
      setFailure(printable(error instanceof ProblemError && error.problem.detail ? error.problem.detail : messageOf(error)))
    } finally {
      lock.current = false
      setPending(false)
    }
  }
  return (
    <Panel as="section" aria-label="Allowlist review" className={panel}>
      <h2 className="m-0 text-subtitle">Saved allowlist</h2>
      {view.rules.length === 0 && <p className="m-0">No permitted pairs saved.</p>}
      {view.rules.map((r) => (
        <p key={r.address + '/' + String(r.port)} className={'m-0 ' + code}>
          {`${printable(r.address)} · TCP ${String(r.port)} · ${r.expires_at ? 'Expires ' + daySecond(r.expires_at) : 'No expiry'}`}
        </p>
      ))}
      {message && <p className="m-0">{message}</p>}
      {failure && (
        <p className="m-0 text-danger" role="alert">
          {failure}
        </p>
      )}
      {conflict && (
        <div>
          <Button
            variant="outline"
            onClick={() =>
              void refresh().then(
                () => {
                  setFailure('')
                  setConflict(false)
                },
                (error: unknown) => setFailure(printable(messageOf(error))),
              )
            }
          >
            Reload workload review
          </Button>
        </div>
      )}
      {writable && !conflict && !editing && (
        <div className={row}>
          {available.map((a) => (
            <Button key={a} variant="outline" onClick={() => open(a)}>
              {OPEN[a]}
            </Button>
          ))}
        </div>
      )}
      {editing && (
        <form
          onSubmit={(e) => {
            e.preventDefault()
            void submit()
          }}
        >
          <fieldset disabled={pending} className="m-0 flex min-w-0 flex-col gap-[12px] border border-border p-[16px]">
            <legend className="text-subtitle">{OPEN[editing]}</legend>
            <p className="m-0">{EFFECT[editing]}</p>
            {editing === 'save' && <RuleEditor rules={rules} edit={setRules} />}
            {(editing === 'trial' || editing === 'confirm') && (
              <>
                <p className={'m-0 ' + code}>
                  Reviewed target · {printable(target.key)} · {printable(target.generation)}
                  <br />
                  Candidate · {printable(view.policy_revision)}
                </p>
                <p className="m-0">Recovery on the host uses the daemon’s data directory and the reviewed workload key and generation.</p>
                <div className="flex flex-wrap items-center justify-between gap-[8px]">
                  <code className={code}>
                    {`sudo ometsuke egress-restore -data <data-directory> -target ${shQuote(printable(target.key))} -generation ${shQuote(printable(target.generation))}`}
                  </code>
                  <Button
                    variant="outline"
                    size={28}
                    onClick={() =>
                      copyRestore.copy(
                        `sudo ometsuke egress-restore -data <data-directory> -target ${shQuote(target.key)} -generation ${shQuote(target.generation)}`,
                      )
                    }
                  >
                    {copyRestore.said || 'Copy restore cmd'}
                  </Button>
                </div>
              </>
            )}
            {needsName && (
              <Field htmlFor="eg-confirm" label="Type the workload name">
                <TextInput
                  id="eg-confirm"
                  mono
                  autoComplete="off"
                  spellCheck={false}
                  placeholder={printable(target.name)}
                  value={typed}
                  onChange={(e) => setTyped(e.target.value)}
                />
              </Field>
            )}
            <Field htmlFor="eg-reason" label="Reason for this change">
              <TextArea id="eg-reason" rows={2} required value={reason} onChange={(e) => setReason(e.target.value)} />
            </Field>
            {needsFourEyes && (
              <Field htmlFor="eg-four-eyes" label="Four-Eyes cosigned approval ID (required)">
                <TextInput
                  id="eg-four-eyes"
                  mono
                  autoComplete="off"
                  placeholder="seal-..."
                  value={fourEyesId}
                  onChange={(e) => setFourEyesId(e.target.value)}
                />
                <span className="font-mono text-caption text-ink-muted">
                  {`Required subject: kind=egress-enforce · subject=${printable(target.key)} — `}
                  <AppLink href={`/governance?tab=four-eyes&kind=egress-enforce&subject=${encodeURIComponent(target.key)}`}>
                    Open Four-Eyes console
                  </AppLink>
                </span>
              </Field>
            )}
            <div className={row}>
              <Button
                type="submit"
                variant="primary"
                seal={editing === 'trial' || editing === 'confirm' ? 'approved' : undefined}
                disabled={!valid}
              >
                {SUBMIT[editing]}
              </Button>
              <Button variant="outline" onClick={() => open()}>
                Cancel
              </Button>
            </div>
          </fieldset>
        </form>
      )}
    </Panel>
  )
}
