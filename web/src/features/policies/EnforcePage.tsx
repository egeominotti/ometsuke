import { useQueryClient } from '@tanstack/react-query'
import { Fragment, type ReactNode, useEffect, useId, useRef, useState } from 'react'
import { useNavigate } from 'react-router'
import { messageOf } from '@/api/hooks/loadable'
import { usePending } from '@/api/hooks/usePending'
import type { EnforceView } from '@/api/pending/policies'
import { useClient } from '@/api/provider'
import { Button, ButtonLink } from '@/components/Button'
import { Field, TextArea, TextInput } from '@/components/Field'
import { NotAvailable } from '@/components/NotAvailable'
import { Notice } from '@/components/Notice'
import { PageHeader } from '@/components/PageHeader'
import { PolicyBlock } from '@/components/PolicyBlock'
import { StatePanel } from '@/components/StatePanel'
import { printable } from '@/domain/ids'
import { policyPath } from './policyWords'

const TITLE = 'Confirm enforcement'
const NO_REASON = 'Give a reason: it is kept in the audit log.'
const RECORDING = 'Recording the seal…'
const REASON_ID = 'ce-reason'
const NAME_ID = 'ce-name'

/** Why the switch was not made: no reason, the name not typed exactly, or the API did not record it. */
type Problem = { kind: 'reason' | 'name' | 'failure'; message: string }

/** Goes back on Escape, unless something on the page (a menu) took the key first. */
function useEscapeTo(to: string) {
  const navigate = useNavigate()
  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.key !== 'Escape' || event.defaultPrevented || event.isComposing) return
      event.preventDefault()
      void navigate(to)
    }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  }, [navigate, to])
}

function Alert({ id, problem }: { id?: string; problem: Problem }) {
  return (
    <p id={id} role="alert" className="m-0 text-danger">
      {problem.message}
    </p>
  )
}

/**
 * The sealed switch (ConfirmEnforce:25-73). Nothing here switches a policy until a person presses
 * "Seal and enforce" with a reason and the policy's name typed exactly (AGENTS.md hard rule 3): no
 * form, so no key submits it, and no default fills either field.
 */
function SealedSwitch({ view, back }: { view: EnforceView; back: string }) {
  const client = useClient()
  const queries = useQueryClient()
  const navigate = useNavigate()
  const titleId = useId()
  const reasonField = useRef<HTMLTextAreaElement>(null)
  const nameField = useRef<HTMLInputElement>(null)
  const [reason, setReason] = useState('')
  const [typed, setTyped] = useState('')
  const [problem, setProblem] = useState<Problem | undefined>(undefined)
  const [busy, setBusy] = useState(false)
  // A switch recorded after the person left must not take them to the audit log.
  const here = useRef(true)
  useEffect(() => {
    here.current = true
    return () => {
      here.current = false
    }
  }, [])

  const name = printable(view.name)
  const seal = () => {
    if (busy) return
    const given = reason.trim()
    if (given === '') {
      setProblem({ kind: 'reason', message: NO_REASON })
      reasonField.current?.focus()
      return
    }
    // Exactly: no trimming, no case folding. A name with hidden characters cannot be typed, so it cannot be switched.
    if (typed !== view.name) {
      setProblem({ kind: 'name', message: `Type ${name} exactly to confirm.` })
      nameField.current?.focus()
      return
    }
    setBusy(true)
    setProblem(undefined)
    client.policies.switchToEnforce(view.name, given).then(
      () => {
        void queries.invalidateQueries({ queryKey: ['pending', 'policies'] })
        if (here.current) void navigate('/audit')
      },
      (error: unknown) => {
        if (!here.current) return
        setProblem({ kind: 'failure', message: messageOf(error) })
        setBusy(false)
      },
    )
  }
  const problemOf = (kind: Problem['kind']) => (problem?.kind === kind ? problem : undefined)
  const reasonProblem = problemOf('reason')
  const nameProblem = problemOf('name')
  const failure = problemOf('failure')

  return (
    <div
      role="dialog"
      aria-labelledby={titleId}
      aria-busy={busy ? true : undefined}
      className="box-border flex w-full max-w-[680px] flex-col gap-[20px] border border-border-strong bg-surface p-[32px] shadow-overlay"
    >
      <div className="flex items-start gap-[16px]">
        <PolicyBlock standing="enforcing" size={44} className="shrink-0" />
        <div className="flex min-w-0 grow flex-col gap-[4px]">
          <h1 id={titleId} className="m-0 text-title">
            Switch <span className="font-mono font-medium">{name}</span> to enforce
          </h1>
          <p className="m-0 text-ink-muted">{printable(view.effect)}</p>
        </div>
      </div>
      {view.warning !== undefined && (
        <Notice roomy title={printable(view.warning.title)}>
          <div className="grid grid-cols-[minmax(0,1fr)_auto] gap-x-[16px] gap-y-[4px] font-mono text-code">
            {view.warning.rows.map((row, index) => (
              <Fragment key={index}>
                <span>{printable(row.command)}</span>
                <span className="text-ink-muted">{printable(row.seen)}</span>
              </Fragment>
            ))}
          </div>
          <div>{printable(view.warning.advice)}</div>
        </Notice>
      )}
      <dl className="m-0 grid grid-cols-[repeat(auto-fit,minmax(180px,1fr))] gap-x-[24px] gap-y-[12px]">
        {view.facts.map((fact, index) => (
          <div key={index} className="flex flex-col gap-[2px]">
            <dt className="text-label text-ink-muted uppercase">{printable(fact.label)}</dt>
            <dd className="m-0">{printable(fact.value)}</dd>
          </div>
        ))}
      </dl>
      <Field label="Reason, kept in the audit log" htmlFor={REASON_ID}>
        <TextArea
          ref={reasonField}
          id={REASON_ID}
          rows={2}
          value={reason}
          aria-invalid={reasonProblem !== undefined ? true : undefined}
          aria-describedby={reasonProblem !== undefined ? `${REASON_ID}-problem` : undefined}
          onChange={(event) => setReason(event.target.value)}
        />
        {reasonProblem !== undefined && <Alert id={`${REASON_ID}-problem`} problem={reasonProblem} />}
      </Field>
      <Field label="Type the policy name to confirm" htmlFor={NAME_ID}>
        <TextInput
          ref={nameField}
          id={NAME_ID}
          mono
          className="w-full"
          placeholder={name}
          autoComplete="off"
          autoCapitalize="off"
          spellCheck={false}
          value={typed}
          aria-invalid={nameProblem !== undefined ? true : undefined}
          aria-describedby={nameProblem !== undefined ? `${NAME_ID}-problem` : undefined}
          onChange={(event) => setTyped(event.target.value)}
        />
        {nameProblem !== undefined && <Alert id={`${NAME_ID}-problem`} problem={nameProblem} />}
      </Field>
      {/* While the switch is recorded the button keeps the focus but does nothing (aria-disabled, not disabled). */}
      <div className="flex flex-wrap items-center gap-[12px]">
        <Button variant="primary" seal="可" aria-disabled={busy ? true : undefined} onClick={seal}>
          Seal and enforce
        </Button>
        <ButtonLink variant="outline" size={36} href={back}>
          Keep watching
        </ButtonLink>
        <span className="grow" />
        <span className="text-caption text-ink-muted">{`Sealed as ${printable(view.sealedAs)}`}</span>
      </div>
      {failure !== undefined && <Alert problem={failure} />}
      {/* Out of the flow (absolute) and empty while idle, so the dialog looks as the mockup draws it. */}
      <p role="status" className="sr-only">
        {busy ? RECORDING : ''}
      </p>
    </div>
  )
}

/** The states of the page before the switch can be drawn, at the dialog's width. */
function Frame({ children }: { children: ReactNode }) {
  return <div className="flex w-full max-w-[680px] flex-col gap-[16px]">{children}</div>
}

/**
 * Confirm enforcement (ConfirmEnforce:23-74): the one place a policy is switched to enforce. It
 * says what will change and asks for a person's seal. Escape and "Keep watching" go back to the
 * policy. `name` comes from the address.
 */
export function EnforcePage({ name }: { name: string }) {
  const back = policyPath(name)
  useEscapeTo(back)
  const view = usePending(['policies', 'enforce', name], (c) => c.policies.enforcePreview(name))
  if (view.status === 'ready') return <SealedSwitch key={view.data.name} view={view.data} back={back} />
  return (
    <Frame>
      {view.status === 'unavailable' ? (
        <NotAvailable area="policies" seal="令" title={TITLE} />
      ) : (
        <>
          <PageHeader title={TITLE} crumb={{ label: printable(name), to: back }} />
          {view.status === 'loading' ? (
            <StatePanel state="loading">Reading what the switch will change</StatePanel>
          ) : (
            <StatePanel state="error" onRetry={() => view.retry()}>
              {view.message}
            </StatePanel>
          )}
        </>
      )}
    </Frame>
  )
}
