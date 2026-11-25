import { useEffect, useRef, useState } from 'react'
import { useEntry } from '@/api/hooks/useEntry'
import { usePending } from '@/api/hooks/usePending'
import { AppLink } from '@/components/AppLink'
import { ButtonLink } from '@/components/Button'
import { CommandWell } from '@/components/CommandWell'
import { DefinitionList, type DefinitionRow } from '@/components/DefinitionList'
import { IncompleteMark } from '@/components/IncompleteMark'
import { Notice } from '@/components/Notice'
import { Panel } from '@/components/Panel'
import { RichText } from '@/components/RichText'
import { StatePanel } from '@/components/StatePanel'
import { SeverityTag } from '@/components/Tag'
import { type DetailRow, detailRows } from './detailRows'

export const EMPTY = 'No entries yet. They appear here as the kernel reports them.'

const ASIDE = 'min-w-0 flex-[2_1_360px]'
const LABEL = 'text-label text-ink-muted uppercase'

/** The short exec ID as text that copies the full one (Events:102); plain text without a clipboard. */
function ExecId({ text, full }: { text: string; full: string }) {
  const [said, setSaid] = useState('')
  const timer = useRef<number | undefined>(undefined)
  useEffect(() => () => window.clearTimeout(timer.current), [])
  if (typeof navigator === 'undefined' || typeof navigator.clipboard?.writeText !== 'function') return text
  const say = (words: string) => {
    setSaid(words)
    window.clearTimeout(timer.current)
    timer.current = window.setTimeout(() => setSaid(''), 3000)
  }
  const copy = () => {
    navigator.clipboard.writeText(full).then(
      () => say('Copied'),
      () => say('Could not copy'),
    )
  }
  return (
    <>
      <button
        type="button"
        aria-label={`Copy the exec ID ${text}`}
        onClick={copy}
        className="cursor-pointer border-0 bg-transparent p-0 text-left [color:inherit] [font:inherit] [letter-spacing:inherit]"
      >
        {text}
      </button>
      <span role="status" className="sr-only">
        {said}
      </span>
    </>
  )
}

function toDefinition(row: DetailRow): DefinitionRow {
  switch (row.kind) {
    case 'mono':
    case 'text':
      return { label: row.label, value: row.text, mono: row.kind === 'mono' }
    case 'execId':
      return { label: row.label, value: <ExecId text={row.text} full={row.full} />, mono: true }
    case 'container':
      return {
        label: row.label,
        value: (
          <>
            {`${row.name} `}
            <span className="font-mono text-[12px] text-ink-muted">{row.id}</span>
          </>
        ),
      }
    case 'policy':
      return {
        label: row.label,
        value: (
          <AppLink href={row.to} className="font-mono text-[13px]">
            {row.text}
          </AppLink>
        ),
      }
    case 'action':
      return { label: row.label, value: <span className={row.danger ? 'font-semibold text-danger' : undefined}>{row.text}</span> }
  }
}

/** One entry with what the desk says of it (Events:90-125). */
function EntryAside({ id }: { id: string }) {
  const detail = useEntry(id)
  const insight = usePending(['desk', 'entry', id], (c) => c.desk.forEntry(id))
  if (detail.status !== 'ready') {
    return (
      <aside aria-label="Selected entry" className={ASIDE}>
        {detail.status === 'error' ? (
          <StatePanel state="error" onRetry={() => detail.retry()}>
            {detail.message}
          </StatePanel>
        ) : (
          <StatePanel state="loading" />
        )}
      </aside>
    )
  }
  const view = detailRows(detail.data, insight.status === 'ready' ? insight.data : undefined)
  return (
    <Panel
      as="aside"
      ticks
      aria-label="Selected entry"
      aria-busy={insight.status === 'loading' ? true : undefined}
      className={`${ASIDE} flex flex-col gap-[16px] p-[20px]`}
    >
      <div className="flex flex-wrap items-center gap-[10px]">
        <SeverityTag severity={view.severity} size="head" />
        <span className="font-mono text-code-sm text-ink-muted">{view.head}</span>
      </div>
      <h2 className="m-0 text-title">{view.title}</h2>
      {view.gaps !== '' && (
        <div className="flex items-center gap-[8px] text-warning">
          <IncompleteMark label={view.gaps} decorative />
          <span>{view.gaps}</span>
        </div>
      )}
      <CommandWell copyText={view.command}>{view.command}</CommandWell>
      <DefinitionList labelWidth={112} rows={view.rows.map(toDefinition)} />
      {view.explanation !== undefined && (
        <div className="flex flex-col gap-[6px] border-t border-border pt-[14px]">
          <span className={LABEL}>In plain words, from the language model</span>
          <p className="m-0">
            <RichText value={view.explanation} />
          </p>
          {view.askTo !== undefined && (
            <AppLink href={view.askTo} className="text-[13px] leading-5">
              Ask the model about it
            </AppLink>
          )}
        </div>
      )}
      <Notice title="How far to trust this entry">
        <div>
          Credentials were recorded when the process started and may have changed since. The command line is written by the
          process itself and can be forged.
        </div>
      </Notice>
      {(view.lineageTo !== undefined || view.caseTo !== undefined) && (
        <div className="flex flex-wrap gap-[8px]">
          {view.lineageTo !== undefined && (
            <ButtonLink variant="primary" href={view.lineageTo}>
              See its lineage
            </ButtonLink>
          )}
          {view.caseTo !== undefined && (
            <ButtonLink variant="outline" href={view.caseTo}>
              Read the case
            </ButtonLink>
          )}
        </div>
      )}
    </Panel>
  )
}

export interface SelectedEntryProps {
  id: string | undefined
  /** What the ledger is doing, for the aside while no entry is chosen. */
  ledger: { status: 'loading' | 'ready' | 'error'; message?: string; retry: () => void }
}

/** The aside of Events: the chosen entry, or the ledger's own state while there is none. */
export function SelectedEntry({ id, ledger }: SelectedEntryProps) {
  if (id !== undefined) return <EntryAside key={id} id={id} />
  return (
    <aside aria-label="Selected entry" className={ASIDE}>
      {ledger.status === 'loading' && <StatePanel state="loading" />}
      {ledger.status === 'error' && (
        <StatePanel state="error" onRetry={() => ledger.retry()}>
          {ledger.message}
        </StatePanel>
      )}
      {ledger.status === 'ready' && <StatePanel state="empty">{EMPTY}</StatePanel>}
    </aside>
  )
}
