import { useState } from 'react'
import { useLocation } from 'react-router'
import { usePending } from '@/api/hooks/usePending'
import type { AuditRow, AuditVerdict } from '@/api/pending/audit'
import { useClient } from '@/api/provider'
import { Button, ButtonDownload } from '@/components/Button'
import { PageHeader } from '@/components/PageHeader'
import { PageStates } from '@/components/PageStates'
import { Panel } from '@/components/Panel'
import { Seal } from '@/components/Seal'
import { SectionSeal } from '@/components/SectionSeal'
import { VerdictMark } from '@/components/VerdictMark'
import { StatePanel } from '@/components/StatePanel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'

interface SealedNotice {
  what: string
  verdict: string
}

function readSealedNotice(state: unknown): SealedNotice | undefined {
  if (!state || typeof state !== 'object' || !('sealed' in state)) return undefined
  const sealed = (state as { sealed?: unknown }).sealed
  if (!sealed || typeof sealed !== 'object') return undefined
  const what = (sealed as { what?: unknown }).what
  const verdict = (sealed as { verdict?: unknown }).verdict
  if (typeof what !== 'string' || typeof verdict !== 'string') return undefined
  return { what, verdict }
}

const TITLE = 'Audit log'
const NOTHING = 'Nothing has been sealed or changed yet.'

// Every class is written whole so Tailwind finds it (AuditLog:35, 43).
const GRID = 'grid grid-cols-[128px_40px_minmax(0,1.2fr)_minmax(0,1fr)_110px] gap-x-[16px] gap-y-0'

const VERDICTS: readonly string[] = ['approved', 'rejected', 'machine'] satisfies AuditVerdict[]

/** The head of the page; `exportTo` is the path of the export, offered once there is something to export. */
function Header({ exportTo }: { exportTo?: string }) {
  return (
    <PageHeader seal={<SectionSeal icon="record" size={32} />} title={TITLE}>
      {exportTo !== undefined && (
        <ButtonDownload variant="outline" strong href={exportTo}>
          Export as JSON lines
        </ButtonDownload>
      )}
    </PageHeader>
  )
}

/** The seal of an entry; a verdict a newer server sends and this interface does not know is printed as its word. */
function Verdict({ verdict }: { verdict: string }) {
  if (!VERDICTS.includes(verdict)) return <span className="text-caption wrap-anywhere text-ink-muted">{printable(verdict)}</span>
  return <Seal verdict={verdict as AuditVerdict} size={30} glyph={15} />
}

function Row({ row }: { row: AuditRow }) {
  return (
    <div role="row" className={`${GRID} min-h-[56px] items-center border-t border-border px-[20px]`}>
      <div role="cell" className="font-mono text-code-sm text-ink-muted">
        {daySecond(row.at)}
      </div>
      <div role="cell">
        <Verdict verdict={row.verdict} />
      </div>
      <div role="cell" className="flex min-w-0 flex-col">
        <span className="font-semibold">{printable(row.what)}</span>
        <span
          title={printable(row.target)}
          className="overflow-hidden font-mono text-code-sm text-ellipsis whitespace-nowrap text-ink-muted"
        >
          {printable(row.target)}
        </span>
      </div>
      <div role="cell" className="text-ink-muted">
        {printable(row.reason)}
      </div>
      <div role="cell">{printable(row.by)}</div>
    </div>
  )
}

/** The entries (AuditLog:33-55), in the order the API sent them. Nothing here changes one. */
function AuditTable({ rows }: { rows: AuditRow[] }) {
  return (
    <Panel as="section" scroll label="Audit entries">
      <div role="table" aria-label="Audit log" className="min-w-[900px]">
        <div role="row" className={`${GRID} bg-surface-sunken px-[20px] py-[8px] text-label text-ink-muted uppercase`}>
          <div role="columnheader">When, UTC</div>
          <div role="columnheader">Seal</div>
          <div role="columnheader">What changed</div>
          <div role="columnheader">Reason given</div>
          <div role="columnheader">By</div>
        </div>
        {rows.map((row, index) => {
          const rowId = 'id' in row && (typeof row.id === 'string' || typeof row.id === 'number') ? String(row.id) : `${String(index)}:${row.at}:${row.what}:${row.target}`
          return <Row key={rowId} row={row} />
        })}
      </div>
    </Panel>
  )
}

function Log({ rows }: { rows: AuditRow[] }) {
  return (
    <>
      <p className="m-0 max-w-[78ch] text-[15px] leading-[22px]">
        Review case decisions and policy changes, newest first. Each entry records who acted, what changed and the reason given.
      </p>
      {rows.length === 0 ? (
        <StatePanel state="empty">{NOTHING}</StatePanel>
      ) : (
        <>
          <AuditTable rows={rows} />
          <p className="m-0 text-caption text-ink-muted">
            <VerdictMark verdict="approved" /> approved by a person, <VerdictMark verdict="rejected" /> rejected by a person. A dashed square is
            something Ometsuke did by itself, which never includes killing, isolating or enforcing.
          </p>
        </>
      )}
    </>
  )
}

/**
 * Audit log (AuditLog:25-57): every seal a person gave and every change Ometsuke made, as a
 * record that is only ever added to. The page reads it; nothing here writes, edits or seals.
 */
export function AuditPage() {
  const client = useClient()
  const location = useLocation()
  const [dismissed, setDismissed] = useState(false)
  const sealedNotice = dismissed ? undefined : readSealedNotice(location.state)
  const view = usePending(['audit', 'entries'], (c) => c.audit.entries())
  return (
    <PageStates view={view} area="audit" seal="record" title={TITLE} header={<Header />} reading="Reading the audit log">
      {({ rows }) => (
        <>
          <Header exportTo={rows.length > 0 ? client.audit.exportTo() : undefined} />
          {sealedNotice !== undefined && (
            <div
              role="status"
              className="flex flex-wrap items-center justify-between gap-[10px] border border-success bg-surface-raised px-[14px] py-[8px] text-caption"
            >
              <div className="flex flex-wrap items-center gap-[8px]">
                <Tag tone="success" filled>
                  Seal recorded
                </Tag>
                <span className="font-mono text-code-sm text-ink">{printable(sealedNotice.what)}</span>
                <span className="text-ink-muted">{printable(sealedNotice.verdict)}</span>
              </div>
              <Button variant="outline" size={28} onClick={() => setDismissed(true)}>
                Dismiss
              </Button>
            </div>
          )}
          <Log rows={rows} />
        </>
      )}
    </PageStates>
  )
}
