import { useRef, useState } from 'react'
import { useNavigate } from 'react-router'
import { requireReason, useSeal } from '@/api/hooks/useSeal'
import type { CaseView } from '@/api/pending/desk'
import { useClient } from '@/api/provider'
import { AppLink } from '@/components/AppLink'
import { Button } from '@/components/Button'
import { Field, TextArea } from '@/components/Field'
import { Panel } from '@/components/Panel'
import { Seal } from '@/components/Seal'
import { SealAlert, SealStatus } from '@/components/SealStatus'
import { printable } from '@/domain/ids'

const PROBLEM_ID = 'case-reason-problem'

type Verdict = 'approved' | 'rejected'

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
  const sealing = useSeal<'reason'>({ invalidate: ['pending', 'desk'] })
  const busy = sealing.busy
  const reasonProblem = sealing.problemOf('reason')

  const seal = (verdict: Verdict) =>
    sealing.run(
      [requireReason(reason, field)],
      () => client.desk.seal(view.id, verdict, reason.trim()),
      () => void navigate('/audit'),
    )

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
          aria-invalid={reasonProblem !== undefined ? true : undefined}
          aria-describedby={reasonProblem !== undefined ? PROBLEM_ID : undefined}
          onChange={(event) => setReason(event.target.value)}
        />
        {reasonProblem !== undefined && <SealAlert id={PROBLEM_ID} message={reasonProblem.message} />}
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
      <SealStatus busy={busy} failure={sealing.problemOf('failure')?.message} />
      <AppLink href={view.seal.lineageTo} className="text-[13px] leading-5">
        Look at the lineage before deciding
      </AppLink>
    </Panel>
  )
}
