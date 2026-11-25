import { usePending } from '@/api/hooks/usePending'
import type { AuditRow, AuditVerdict } from '@/api/pending/audit'
import { Button } from '@/components/Button'
import { NotAvailable } from '@/components/NotAvailable'
import { useNotYet } from '@/components/NotYet'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { Seal } from '@/components/Seal'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'

const TITLE = 'Audit log'
const NOTHING = 'Nothing has been sealed or changed yet.'

// Every class is written whole so Tailwind finds it (AuditLog:35, 43).
const GRID = 'grid grid-cols-[128px_40px_minmax(0,1.2fr)_minmax(0,1fr)_110px] gap-x-[16px] gap-y-0'

const VERDICTS: readonly string[] = ['approved', 'rejected', 'machine'] satisfies AuditVerdict[]

function Header({ exportable = false }: { exportable?: boolean }) {
  const notYet = useNotYet()
  return (
    <PageHeader seal={<SectionSeal char="録" size={32} />} title={TITLE}>
      {/* Exporting needs the audit backend, which has no source yet (reference section 5). */}
      {exportable && (
        <Button variant="outline" strong onClick={notYet}>
          Export as JSON lines
        </Button>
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
        <span className="overflow-hidden font-mono text-code-sm text-ellipsis whitespace-nowrap text-ink-muted">{printable(row.target)}</span>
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
    <Panel as="section" scroll aria-label="Audit entries">
      <div role="table" aria-label="Audit log" className="min-w-[900px]">
        <div role="row" className={`${GRID} bg-surface-sunken px-[20px] py-[8px] text-label text-ink-muted uppercase`}>
          <div role="columnheader">When, UTC</div>
          <div role="columnheader">Seal</div>
          <div role="columnheader">What changed</div>
          <div role="columnheader">Reason given</div>
          <div role="columnheader">By</div>
        </div>
        {rows.map((row, index) => (
          <Row key={`${index}:${row.at}`} row={row} />
        ))}
      </div>
    </Panel>
  )
}

function Log({ rows }: { rows: AuditRow[] }) {
  return (
    <>
      <p className="m-0 max-w-[78ch] text-[15px] leading-[22px]">
        Every change to what the kernel enforces, who sealed it and why. Entries are only ever added.
      </p>
      {rows.length === 0 ? (
        <StatePanel state="empty">{NOTHING}</StatePanel>
      ) : (
        <>
          <AuditTable rows={rows} />
          <p className="m-0 text-caption text-ink-muted">
            <span lang="ja">可</span> approved by a person, <span lang="ja">否</span> rejected by a person. A dashed square is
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
  const view = usePending(['audit', 'entries'], (c) => c.audit.entries())
  if (view.status === 'unavailable') return <NotAvailable area="audit" seal="録" title={TITLE} />
  if (view.status === 'loading') {
    return (
      <>
        <Header />
        <StatePanel state="loading">Reading the audit log</StatePanel>
      </>
    )
  }
  if (view.status === 'error') {
    return (
      <>
        <Header />
        <StatePanel state="error" onRetry={() => view.retry()}>
          {view.message}
        </StatePanel>
      </>
    )
  }
  return (
    <>
      <Header exportable={view.data.rows.length > 0} />
      <Log rows={view.data.rows} />
    </>
  )
}
