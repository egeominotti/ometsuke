import { Fragment, type ReactNode, useId, useRef, useState } from 'react'
import { useNavigate } from 'react-router'
import { requireReason, useSeal } from '@/api/hooks/useSeal'
import type { EnforceView } from '@/api/pending/policies'
import { useClient } from '@/api/provider'
import { AppLink } from '@/components/AppLink'
import { Button, ButtonLink } from '@/components/Button'
import { Field, TextArea, TextInput } from '@/components/Field'
import { Notice } from '@/components/Notice'
import { PolicyBlock } from '@/components/PolicyBlock'
import { SealAlert, SealStatus } from '@/components/SealStatus'
import { printable } from '@/domain/ids'
import { BlastRadiusPanel } from './BlastRadiusPanel'

const REASON_ID = 'ce-reason'
const NAME_ID = 'ce-name'
const FOUR_EYES_ID = 'ce-four-eyes'

/** The frame of the dialog and its head: what is switched and the page's sentence (ConfirmEnforce:25-32). */
export function Dialog({
  name,
  title,
  sentence,
  watching = false,
  busy = false,
  children,
}: {
  name?: string
  title?: ReactNode
  sentence: string
  watching?: boolean
  busy?: boolean
  children: ReactNode
}) {
  const titleId = useId()
  return (
    <div
      role="dialog"
      aria-labelledby={titleId}
      aria-busy={busy ? true : undefined}
      className="box-border flex w-full max-w-[680px] flex-col gap-[20px] border border-border-strong bg-surface p-[32px] shadow-overlay"
    >
      <div className="flex items-start gap-[16px]">
        <PolicyBlock standing={watching ? 'watching' : 'enforcing'} size={44} className="shrink-0" />
        <div className="flex min-w-0 grow flex-col gap-[4px]">
          <h1 id={titleId} className="m-0 text-title">
            {title ?? (
              <>
                Switch <span className="font-mono font-medium">{name}</span> to enforce
              </>
            )}
          </h1>
          <p className="m-0 text-ink-muted">{sentence}</p>
        </div>
      </div>
      {children}
    </div>
  )
}

function Warning({ warning }: { warning: NonNullable<EnforceView['warning']> }) {
  return (
    <Notice roomy title={printable(warning.title)}>
      <div className="grid grid-cols-[minmax(0,1fr)_auto] gap-x-[16px] gap-y-[4px] font-mono text-code">
        {warning.rows.map((row, index) => (
          <Fragment key={index}>
            <span>{printable(row.command)}</span>
            <span className="text-ink-muted">{printable(row.seen)}</span>
          </Fragment>
        ))}
      </div>
      <div>{printable(warning.advice)}</div>
    </Notice>
  )
}

export function Facts({ facts }: { facts: EnforceView['facts'] }) {
  return (
    <dl className="m-0 grid grid-cols-[repeat(auto-fit,minmax(180px,1fr))] gap-x-[24px] gap-y-[12px]">
      {facts.map((fact, index) => (
        <div key={index} className="flex flex-col gap-[2px]">
          <dt className="text-label text-ink-muted uppercase">{printable(fact.label)}</dt>
          <dd className="m-0">{printable(fact.value)}</dd>
        </div>
      ))}
    </dl>
  )
}

/** The API says this policy may not be switched now: its reason is the sentence, and nothing is sealed. */
export function RefusedSwitch({ view, back, watching = false }: { view: EnforceView; back: string; watching?: boolean }) {
  return (
    <Dialog
      name={printable(view.name)}
      watching={watching}
      title={watching ? 'Return to watching' : undefined}
      sentence={
        watching
          ? 'This policy cannot be returned to watching now.'
          : printable(view.whyNot ?? 'This policy cannot be switched to enforce now.')
      }
    >
      <Facts facts={view.facts} />
      <div className="flex flex-wrap items-center gap-[12px]">
        <ButtonLink variant="outline" size={36} href={back}>
          Back to the policy
        </ButtonLink>
      </div>
    </Dialog>
  )
}

/**
 * The sealed switch (ConfirmEnforce:25-73). Nothing here switches a policy until a person presses
 * "Confirm enforcement" with a reason and the policy's name typed exactly (AGENTS.md hard rule 3): no
 * form, so no key submits it, and no default fills either field.
 */
export function SealedSwitch({
  view,
  back,
  watching = false,
  confirmProposal,
}: {
  view: EnforceView
  back: string
  watching?: boolean
  confirmProposal?: (reason: string, fourEyesApprovalId?: string) => Promise<void>
}) {
  const client = useClient()
  const navigate = useNavigate()
  const reasonField = useRef<HTMLTextAreaElement>(null)
  const nameField = useRef<HTMLInputElement>(null)
  const fourEyesField = useRef<HTMLInputElement>(null)
  const [reason, setReason] = useState('')
  const [typed, setTyped] = useState('')
  const [approvalId, setApprovalId] = useState('')
  const sealing = useSeal<'reason' | 'name' | 'fourEyes'>({
    invalidate: [['pending', 'policies'], ['pending', 'audit'], ['instruments'], ['protection-mode']],
  })
  const busy = sealing.busy
  const reasonProblem = sealing.problemOf('reason')
  const nameProblem = sealing.problemOf('name')
  const fourEyesProblem = sealing.problemOf('fourEyes')
  const name = printable(view.name)
  const needsFourEyes = !watching && view.requireFourEyes === true

  const seal = () =>
    sealing.run(
      [
        requireReason(reason, reasonField),
        // Exactly: no trimming, no case folding. A name with hidden characters cannot be typed, so it cannot be switched.
        { kind: 'name', ok: typed === view.name, message: `Type ${name} exactly to confirm.`, field: nameField },
        ...(needsFourEyes
          ? [
              {
                kind: 'fourEyes' as const,
                ok: approvalId.trim() !== '',
                message: 'Enter a cosigned Four-Eyes approval ID from /governance.',
                field: fourEyesField,
              },
            ]
          : []),
      ],
      () => {
        const trimmedApproval = approvalId.trim()
        if (confirmProposal) return confirmProposal(reason.trim(), trimmedApproval !== '' ? trimmedApproval : undefined)
        if (watching) return client.policies.returnToWatching(view.name, reason.trim())
        return trimmedApproval !== ''
          ? client.policies.switchToEnforce(view.name, reason.trim(), undefined, trimmedApproval)
          : client.policies.switchToEnforce(view.name, reason.trim())
      },
      () =>
        void navigate('/audit', {
          state: { sealed: { what: view.name, verdict: watching ? 'returned to watch mode' : 'switched to enforce' } },
        }),
    )

  return (
    <Dialog
      name={name}
      title={
        watching ? (
          <>
            Return <span className="font-mono font-medium">{name}</span> to watching
          </>
        ) : undefined
      }
      watching={watching}
      sentence={
        watching ? 'After you confirm, the kernel stops refusing and killing for this policy and only counts.' : printable(view.effect)
      }
      busy={busy}
    >
      {!watching && view.warning !== undefined && <Warning warning={view.warning} />}
      {!watching && <BlastRadiusPanel policyName={view.name} />}
      {!watching && <Facts facts={view.facts} />}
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
        {reasonProblem !== undefined && <SealAlert id={`${REASON_ID}-problem`} message={reasonProblem.message} />}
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
        {nameProblem !== undefined && <SealAlert id={`${NAME_ID}-problem`} message={nameProblem.message} />}
      </Field>
      {needsFourEyes && (
        <Field label="Four-Eyes cosigned approval ID (required by -require-four-eyes)" htmlFor={FOUR_EYES_ID}>
          <TextInput
            ref={fourEyesField}
            id={FOUR_EYES_ID}
            mono
            className="w-full"
            placeholder="seal-..."
            autoComplete="off"
            value={approvalId}
            aria-invalid={fourEyesProblem !== undefined ? true : undefined}
            aria-describedby={fourEyesProblem !== undefined ? `${FOUR_EYES_ID}-problem` : `${FOUR_EYES_ID}-hint`}
            onChange={(event) => setApprovalId(event.target.value)}
          />
          <span id={`${FOUR_EYES_ID}-hint`} className="font-mono text-caption text-ink-muted">
            {`Required subject: kind=policy-enforce · subject=${name} — `}
            <AppLink
              href={`/governance?${new URLSearchParams({ tab: 'four-eyes', kind: 'policy-enforce', subject: view.name }).toString()}`}
            >
              Open Four-Eyes console
            </AppLink>
          </span>
          {fourEyesProblem !== undefined && <SealAlert id={`${FOUR_EYES_ID}-problem`} message={fourEyesProblem.message} />}
        </Field>
      )}
      {/* While the switch is recorded the button keeps the focus but does nothing (aria-disabled, not disabled). */}
      <div className="flex flex-wrap items-center gap-[12px]">
        <Button variant="primary" seal="approved" aria-disabled={busy ? true : undefined} onClick={seal}>
          {watching ? 'Confirm watch mode' : 'Confirm enforcement'}
        </Button>
        {/* Leaving while the seal is on its way does not take it back, so the link no longer offers to keep watching. */}
        <ButtonLink variant="outline" size={36} href={back}>
          {confirmProposal ? 'Return to protection' : busy ? 'Back to the policy' : watching ? 'Keep enforcing' : 'Keep watching'}
        </ButtonLink>
        <span className="grow" />
        <span className="text-caption text-ink-muted">{`Sealed as ${printable(view.sealedAs)}`}</span>
      </div>
      <SealStatus busy={busy} failure={sealing.problemOf('failure')?.message} />
    </Dialog>
  )
}
