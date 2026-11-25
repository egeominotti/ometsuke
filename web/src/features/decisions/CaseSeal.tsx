import { useEffect, useRef, useState } from 'react'
import { useNavigate } from 'react-router'
import { messageOf } from '@/api/hooks/loadable'
import type { CaseView } from '@/api/pending/desk'
import { useClient } from '@/api/provider'
import { AppLink } from '@/components/AppLink'
import { Button } from '@/components/Button'
import { Field, TextArea } from '@/components/Field'
import { Panel } from '@/components/Panel'
import { Seal } from '@/components/Seal'
import { printable } from '@/domain/ids'

const NO_REASON = 'Give a reason: it is kept in the audit log.'
const RECORDING = 'Recording the seal…'
const PROBLEM_ID = 'case-reason-problem'

type Verdict = 'approved' | 'rejected'

/** Why the seal was not recorded: no reason was given, or the API did not record it. */
type Problem = { kind: 'reason' | 'failure'; message: string }

/**
 * Your seal (DecisionDetail:141-158): the person's decision on the case, with the reason the audit
 * log keeps. Only a person seals: nothing here acts until one of the two buttons is pressed with a
 * reason, and then it records the seal and opens the audit log.
 */
export function CaseSeal({ view }: { view: CaseView }) {
  const client = useClient()
  const navigate = useNavigate()
  const field = useRef<HTMLTextAreaElement>(null)
  const [reason, setReason] = useState(view.seal.reasonDraft)
  const [problem, setProblem] = useState<Problem | undefined>(undefined)
  const [busy, setBusy] = useState(false)
  // A seal recorded after the person left the case must not take them to the audit log.
  const here = useRef(true)
  useEffect(() => {
    here.current = true
    return () => {
      here.current = false
    }
  }, [])

  const seal = (verdict: Verdict) => {
    if (busy) return
    const given = reason.trim()
    if (given === '') {
      setProblem({ kind: 'reason', message: NO_REASON })
      field.current?.focus()
      return
    }
    setBusy(true)
    setProblem(undefined)
    client.desk.seal(view.id, verdict, given).then(
      () => {
        if (here.current) void navigate('/audit')
      },
      (error: unknown) => {
        if (!here.current) return
        setProblem({ kind: 'failure', message: messageOf(error) })
        setBusy(false)
      },
    )
  }

  return (
    <Panel as="section" ticks aria-label="Your seal" aria-busy={busy ? true : undefined} className="flex min-w-0 flex-[2_1_360px] flex-col gap-[14px] p-[20px]">
      <div className="flex items-start gap-[16px]">
        <div className="flex grow flex-col gap-[6px]">
          <h2 className="m-0 text-subtitle">Your seal</h2>
          <p className="m-0 text-ink-muted">{printable(view.seal.note)}</p>
        </div>
        <Seal verdict="owed" size={64} className="shrink-0" />
      </div>
      <Field label="Reason, kept in the audit log" htmlFor="case-reason">
        <TextArea
          ref={field}
          id="case-reason"
          rows={3}
          value={reason}
          aria-invalid={problem?.kind === 'reason' ? true : undefined}
          aria-describedby={problem?.kind === 'reason' ? PROBLEM_ID : undefined}
          onChange={(event) => setReason(event.target.value)}
        />
        {problem !== undefined && (
          <p id={PROBLEM_ID} role="alert" className="m-0 text-danger">
            {problem.message}
          </p>
        )}
      </Field>
      {/* While the seal is recorded the buttons keep the focus but do nothing (aria-disabled, not disabled). */}
      <div className="flex flex-wrap gap-[8px]">
        <Button variant="primary" seal="可" aria-disabled={busy ? true : undefined} onClick={() => seal('approved')}>
          {printable(view.seal.approveLabel)}
        </Button>
        <Button variant="outline" seal="否" aria-disabled={busy ? true : undefined} onClick={() => seal('rejected')}>
          Reject
        </Button>
      </div>
      {/* Out of the flow (absolute) and empty while idle, so the panel looks as the mockup draws it. */}
      <p role="status" className="sr-only">
        {busy ? RECORDING : ''}
      </p>
      <AppLink href={view.seal.lineageTo} className="text-[13px] leading-5">
        Look at the lineage before deciding
      </AppLink>
    </Panel>
  )
}
