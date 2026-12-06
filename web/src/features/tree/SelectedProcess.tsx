import { Fragment } from 'react'
import type { Loadable } from '@/api/hooks/loadable'
import type { components } from '@/api/generated/schema'
import type { ProcessInsight } from '@/api/pending/desk'
import { ButtonLink } from '@/components/Button'
import { CommandWell } from '@/components/CommandWell'
import { DefinitionList, type DefinitionRow } from '@/components/DefinitionList'
import { Panel } from '@/components/Panel'
import { StatePanel } from '@/components/StatePanel'
import { SeverityTag } from '@/components/Tag'
import { textTone } from '@/components/tone'
import { commandLine, printable } from '@/domain/ids'
import { clock } from '@/domain/time'
import { exitStatusWords, lineageWords } from '@/domain/words'
import type { Mark } from '@/domain/tree'
import { didLines, endedWords, livedWords } from './processWords'

type S = components['schemas']

export const NO_SELECTION = 'Select a process to see what it did.'

const ASIDE = 'min-w-0 flex-[2_1_360px]'

export interface SelectedProcessProps {
  process: S['Process'] | undefined
  /** The row's depth, and the process that started it, from the tree. */
  depth: number
  parent: S['Process'] | undefined
  mark: Mark | undefined
  insight: Loadable<ProcessInsight>
}

function rowsOf({ process, depth, parent, insight }: SelectedProcessProps & { process: S['Process'] }): DefinitionRow[] {
  const ended = endedWords(process)
  const status = exitStatusWords(process)
  const facts = insight.status === 'ready' ? (insight.data.facts ?? []) : []
  // A row without a value is left out (reference section 5): the exit code and the working directory too.
  return [
    { label: 'Started', value: process.started === null ? 'unknown' : clock(process.started), mono: true },
    ...(ended === undefined ? [] : [{ label: 'Ended', value: ended, mono: true }]),
    ...(status === undefined ? [] : [{ label: 'Exit status', value: status, mono: true }]),
    { label: 'Started by', value: parent === undefined ? 'unknown' : `${printable(parent.binary)}, pid ${String(parent.pid)}`, mono: true },
    ...(process.cwd === '' ? [] : [{ label: 'Working directory', value: printable(process.cwd), mono: true }]),
    // The API's in_init_tree decides; the depth counts only inside the first process's lineage.
    { label: 'Depth', value: lineageWords(process.in_init_tree, depth) },
    ...facts.map((fact) => ({
      label: printable(fact.label),
      value:
        fact.tone === undefined ? printable(fact.value) : <span className={`${textTone(fact.tone)} font-semibold`}>{printable(fact.value)}</span>,
    })),
  ]
}

/** What the selected process did (ProcessTree:72-79): its entries oldest first, and the kill after the entry that caused it. */
function WhatItDid({ mark }: { mark: Mark | undefined }) {
  const lines = didLines(mark?.entries ?? [])
  if (lines.length === 0) return null
  return (
    <div className="flex flex-col gap-[6px]">
      <div className="text-label text-ink-muted uppercase">What it did</div>
      <div className="grid grid-cols-[100px_minmax(0,1fr)] gap-x-[12px] gap-y-[4px] font-mono text-code-sm">
        {lines.map((line, index) => (
          <Fragment key={`${String(index)}:${line.at}`}>
            <span className="text-ink-muted">{line.at}</span>
            <span className={line.danger === true ? 'text-danger' : undefined}>{line.text}</span>
          </Fragment>
        ))}
      </div>
    </div>
  )
}

/** The process the address names (ProcessTree:58-84), or the words that ask for a choice. */
export function SelectedProcess(props: SelectedProcessProps) {
  const { process, mark, insight } = props
  if (process === undefined) {
    return (
      <aside aria-label="Selected process" className={ASIDE}>
        <StatePanel state="empty">{NO_SELECTION}</StatePanel>
      </aside>
    )
  }
  const caseTo = insight.status === 'ready' ? insight.data.caseTo : undefined
  return (
    <Panel
      as="aside"
      ticks
      aria-label="Selected process"
      aria-busy={insight.status === 'loading' ? true : undefined}
      className={`${ASIDE} flex flex-col gap-[16px] p-[20px]`}
    >
      <div className="flex flex-wrap items-center gap-[10px]">
        {mark !== undefined && <SeverityTag severity={mark.severity} size="head" />}
        <span className="font-mono text-code-sm text-ink-muted">{livedWords(process)}</span>
      </div>
      <CommandWell>{printable(commandLine(process))}</CommandWell>
      <DefinitionList labelWidth={112} rows={rowsOf({ ...props, process })} />
      <WhatItDid mark={mark} />
      <div className="flex flex-wrap gap-[8px]">
        {caseTo !== undefined && (
          <ButtonLink variant="primary" href={caseTo}>
            Read the case
          </ButtonLink>
        )}
        <ButtonLink variant="outline" href={process.container_id === '' ? '/events' : `/events?container=${encodeURIComponent(process.container_id)}`}>
          Its entries in the ledger
        </ButtonLink>
        {process.exited === null && (
          <ButtonLink variant="outline" href={`/memory/${encodeURIComponent(String(process.pid))}`}>
            Memory
          </ButtonLink>
        )}
        <ButtonLink
          variant="outline"
          href={
            '/actions/execute?' +
            new URLSearchParams({
              kind: process.exited !== null && process.container_id !== '' ? 'isolate-container' : 'kill-process',
              ...(process.exited === null ? { pid: String(process.pid) } : {}),
              ...(process.container_id === '' ? {} : { container: process.container_id }),
            }).toString()
          }
        >
          Respond
        </ButtonLink>
      </div>
    </Panel>
  )
}
