import { useRef, useState } from 'react'
import { useNavigate } from 'react-router'
import { OPEN_THE_LINK } from '@/api/hooks/loadable'
import { useAuthIdentity } from '@/api/hooks/useAuthIdentity'
import { useOperatorAccess } from '@/api/hooks/useOperatorAccess'
import { requireReason, useSeal } from '@/api/hooks/useSeal'
import type { CaseView, RecordedSeal } from '@/api/pending/desk'
import { useClient } from '@/api/provider'
import { AppLink } from '@/components/AppLink'
import { Button, ButtonLink } from '@/components/Button'
import { Field, TextArea } from '@/components/Field'
import { Panel } from '@/components/Panel'
import { Seal } from '@/components/Seal'
import { SealAlert, SealStatus } from '@/components/SealStatus'
import { printable } from '@/domain/ids'
import { dayMinute } from '@/domain/time'

const PROBLEM_ID = 'case-reason-problem'

type Verdict = 'approved' | 'rejected'

const VERDICT_WORDS: Record<Verdict, string> = { approved: 'Approved', rejected: 'Rejected' }

/**
 * The place of the seal on a case. The seal is offered only when the desk says the case may be
 * sealed (`canSeal`); otherwise the panel shows the seal the case has, and nothing can seal it.
 */
export function CaseSeal({ view }: { view: CaseView }) {
  return view.canSeal ? <OpenSeal view={view} /> : <Recorded view={view} />
}

/** A verdict this interface draws; a newer server's word is printed as it came, with no seal drawn. */
const knownVerdict = (verdict: string): verdict is Verdict => Object.hasOwn(VERDICT_WORDS, verdict)

/** What the panel says of a case it does not offer to seal: the seal it has, or why there is none. */
function recordedWords(status: string, sealed: RecordedSeal | undefined): string {
  if (sealed === undefined) return status === 'sealed' ? 'Sealed' : 'This case cannot be sealed now.'
  const verdict = knownVerdict(sealed.verdict) ? VERDICT_WORDS[sealed.verdict] : printable(sealed.verdict)
  return `${verdict} by ${printable(sealed.by)}, ${dayMinute(sealed.at)}`
}

const CONTAINER_ID_RE = /^[a-f0-9]{12,64}$/iu

function actionHref(view: CaseView): string {
  const params = new URLSearchParams({ case_id: view.id })
  const pid = view.evidence.find((row) => row.pid !== undefined && row.pid >= 2)?.pid
  if (pid !== undefined) params.set('pid', String(pid))
  const match = /^\/tree\/([^/?]+)/.exec(view.seal.lineageTo)
  let validContainer = false
  if (match?.[1]) {
    let decoded = match[1]
    try {
      decoded = decodeURIComponent(match[1])
    } catch {
      // Keep raw segment if malformed percent-encoding.
    }
    if (CONTAINER_ID_RE.test(decoded)) {
      params.set('container', decoded)
      params.set('kind', 'isolate-container')
      validContainer = true
    }
  }
  if (!validContainer && pid !== undefined) {
    params.set('kind', 'freeze-process')
  }
  return `/actions/execute?${params.toString()}`
}

/**
 * A sealed case, or one the desk does not offer to seal: the verdict, who gave it, when and the
 * reason the audit log keeps, in the open seal's layout without its controls. No mockup draws it.
 */
function Recorded({ view }: { view: CaseView }) {
  const { status, sealed } = view
  return (
    <Panel as="section" aria-label="The seal" className="flex min-w-0 flex-[2_1_360px] flex-col gap-[14px] p-[20px]">
      <div className="flex items-start gap-[16px]">
        <div className="flex grow flex-col gap-[6px]">
          <h2 className="m-0 text-subtitle">The seal</h2>
          <p className="m-0 text-ink-muted">{recordedWords(status, sealed)}</p>
        </div>
        {sealed !== undefined && knownVerdict(sealed.verdict) && <Seal verdict={sealed.verdict} size={64} className="shrink-0" />}
      </div>
      {sealed !== undefined && (
        <div className="flex flex-col gap-[4px]">
          <span className="text-label text-ink-muted uppercase">Reason, kept in the audit log</span>
          <p className="m-0 wrap-anywhere">{printable(sealed.reason)}</p>
        </div>
      )}
      <div className="flex flex-wrap gap-[8px]">
        {sealed?.verdict === 'approved' && (
          <ButtonLink variant="outline" href={actionHref(view)}>
            Execute response action
          </ButtonLink>
        )}
        <ButtonLink variant="outline" href={'/policies/load?case=' + encodeURIComponent(view.id)}>
          Draft unproven policy
        </ButtonLink>
      </div>
      {view.seal.lineageTo !== '' && (
        <div className="flex flex-wrap gap-[16px]">
          <AppLink href={view.seal.lineageTo} className="text-[13px] leading-5">
            Look at the lineage
          </AppLink>
        </div>
      )}
    </Panel>
  )
}

/**
 * Your decision (DecisionDetail:141-158): the person's decision on the case, with the reason the audit
 * log keeps. Only a person seals: nothing here acts until one of the two buttons is pressed with a
 * reason, and then it records the seal and opens the audit log.
 */
function OpenSeal({ view }: { view: CaseView }) {
  const client = useClient()
  const navigate = useNavigate()
  const access = useOperatorAccess()
  const auth = useAuthIdentity()
  const field = useRef<HTMLTextAreaElement>(null)
  const [reason, setReason] = useState(view.seal.reasonDraft)
  const sealing = useSeal<'reason'>({ invalidate: [['pending', 'desk'], ['pending', 'audit'], ['instruments']] })
  const busy = sealing.busy
  const viewerBlocked = auth.authenticated && !auth.canOperate
  const loopbackBlocked = !auth.authenticated && access.data === false
  const readOnly = viewerBlocked || loopbackBlocked
  const reasonProblem = sealing.problemOf('reason')

  const seal = (verdict: Verdict) => {
    if (readOnly) return
    sealing.run(
      [requireReason(reason, field)],
      () => client.desk.seal(view.id, verdict, reason.trim()),
      () => void navigate('/audit', { state: { sealed: { what: `Case ${view.id}`, verdict } } }),
    )
  }

  return (
    <Panel as="section" ticks aria-label="Your decision" aria-busy={busy ? true : undefined} className="flex min-w-0 flex-[2_1_360px] flex-col gap-[14px] p-[20px]">
      <div className="flex items-start gap-[16px]">
        <div className="flex grow flex-col gap-[6px]">
          <h2 className="m-0 text-subtitle">Your decision</h2>
          <p className="m-0 text-ink-muted">{printable(view.seal.note)}</p>
        </div>
        <Seal verdict="owed" size={64} className="shrink-0" />
      </div>
      {viewerBlocked && (
        <p className="m-0 text-caption text-ink-muted">
          {`Sealing a case requires the operator or admin role (current role: ${printable(auth.identity.role)}).`}
        </p>
      )}
      {loopbackBlocked && <p className="m-0 text-caption text-ink-muted">{`To seal a case, use operator access. ${OPEN_THE_LINK}`}</p>}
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
        <Button variant="primary" seal="approved" aria-disabled={busy || readOnly ? true : undefined} onClick={() => seal('approved')}>
          {printable(view.seal.approveLabel)}
        </Button>
        <Button variant="outline" seal="rejected" aria-disabled={busy || readOnly ? true : undefined} onClick={() => seal('rejected')}>
          Reject
        </Button>
      </div>
      <SealStatus busy={busy} failure={sealing.problemOf('failure')?.message} />
      <div className="flex flex-wrap gap-[16px]">
        <AppLink href={view.seal.lineageTo} className="text-[13px] leading-5">
          Look at the lineage before deciding
        </AppLink>
        <AppLink href={'/policies/load?case=' + encodeURIComponent(view.id)} className="text-[13px] leading-5">
          Draft unproven policy
        </AppLink>
      </div>
    </Panel>
  )
}
