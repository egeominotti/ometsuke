import { useHelpSelection } from '@/features/assistant/helpSelection'
import { AssistLink } from '@/features/assistant/AssistLink'
import { type ReactNode, useMemo, useState } from 'react'
import { Navigate, useNavigate, useParams, useSearchParams } from 'react-router'
import type { components } from '@/api/generated/schema'
import { type ContainerEntries, useContainerEntries } from '@/api/hooks/useContainerEntries'
import { useContainerFreshness } from '@/api/hooks/useContainerFreshness'
import { useContainers } from '@/api/hooks/useContainers'
import { type Loadable, NO_ANSWER } from '@/api/hooks/loadable'
import { usePending } from '@/api/hooks/usePending'
import { useTree } from '@/api/hooks/useTree'
import { InputWell, Select } from '@/components/Field'
import { ContainerIcon } from '@/components/icons/generated'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { InlineRetry } from '@/components/TextButton'
import { findContainer, printable, shortContainerId } from '@/domain/ids'
import { clockMinutes } from '@/domain/time'
import { earliestObserved, flatten, marks, mergeMarks } from '@/domain/tree'
import { SelectedProcess } from './SelectedProcess'
import { TreeFooter, TreeRows } from './TreeRows'

type S = components['schemas']

const NO_CONTAINER = 'No container has run anything yet.'
const NO_PROCESS = 'No process has been recorded in this container yet.'
const TRUNCATED_TREE = 'This container has more processes than the tree holds; the oldest were left out.'
const TRUNCATED_ENTRIES = 'Only the latest 2,000 entries of this container were read; older marks may be missing.'
const NO_MARKS = 'The marks of this container could not be read.'

/** An option of the chooser: the name and the short ID, each printable (the ID may be the address's). */
const optionText = (c: S['Container']): string => {
  const id = printable(shortContainerId(c.id))
  return c.name === '' ? id : `${printable(c.name)}, ${id}`
}

/** What a read that is not ready draws: its wait or its failure; an area that does not answer reads as a failure. */
function Blocked({ read }: { read: Loadable<unknown> }) {
  if (read.status === 'loading') return <StatePanel state="loading" />
  if (read.status === 'ready') return null
  return (
    <StatePanel state="error" onRetry={read.status === 'error' ? () => read.retry() : undefined}>
      {read.status === 'error' ? read.message : NO_ANSWER}
    </StatePanel>
  )
}

/** The place of the lineage while it has nothing to show. */
function Region({ children }: { children: ReactNode }) {
  return <section aria-label="Lineage">{children}</section>
}

/**
 * The container choice (ProcessTree:28-32); the one the address names is among the options, known
 * or not. `current` is the listed ID of the container the address names, or the address itself
 * when no listed container matches it.
 */
function ContainerSelect({ containers, current }: { containers: S['Container'][]; current: string | undefined }) {
  const navigate = useNavigate()
  const options = containers.some((c) => c.id === current) || current === undefined ? containers : [...containers, { id: current, name: '', image: '' }]
  return (
    <InputWell icon={<ContainerIcon size={16} />}>
      <label htmlFor="pt-container" className="sr-only">
        Container
      </label>
      <Select id="pt-container" bare value={current ?? ''} onChange={(event) => void navigate(`/tree/${encodeURIComponent(event.target.value)}`)}>
        {current === undefined && <option value="" hidden />}
        {options.map((c) => (
          <option key={c.id} value={c.id}>
            {optionText(c)}
          </option>
        ))}
      </Select>
    </InputWell>
  )
}

/** The tree of one container with the marks of its entries, and the selected process beside it. */
function TreeBody({ container, name, entries }: { container: string; name: string; entries: ContainerEntries }) {
  const [params, setParams] = useSearchParams()
  const inAddress = params.get('process') ?? undefined
  // A step of the selection shows at once. The router renders every change of the address as a
  // transition, which React renders in 5 ms slices; on a slow machine a tree of 2,000 rows takes
  // more than one, and the step would show a frame or two late. So the step is held here, drawn
  // at once, until the address has it.
  const [step, setStep] = useState<string | undefined>(undefined)
  if (step !== undefined && step === inAddress) setStep(undefined)
  const selected = step ?? inAddress
  const tree = useTree(container)
  const found = useMemo(() => marks(entries.entries), [entries.entries])
  const treeData = tree.status === 'ready' ? tree.data : undefined
  const rows = useMemo(() => (treeData === undefined ? [] : flatten(treeData, selected)), [treeData, selected])
  const chosen = rows.findIndex((r) => r.kind === 'process' && r.process.exec_id === selected)
  const row = rows[chosen]
  const process = row?.kind === 'process' ? row.process : undefined
  // The process that started it is the nearest row above it one level up.
  let parent: (typeof rows)[number] | undefined
  if (row !== undefined) {
    for (let i = chosen - 1; i >= 0; i--) {
      if (rows[i]!.depth === row.depth - 1) {
        parent = rows[i]
        break
      }
    }
  }
  const insight = usePending(['desk', 'process', selected ?? ''], (c) => c.desk.forProcess(selected as string), process !== undefined)
  const since = useMemo(() => (treeData === undefined ? undefined : earliestObserved(treeData, found)), [treeData, found])
  const unobserved = useMemo(
    () =>
      rows.some(
        (r) =>
          r.kind === 'process' && mergeMarks(found, r.foldedExecIds, r.process.exec_id)?.gaps.includes('from-procfs') === true,
      ),
    [rows, found],
  )
  const selectedMark = useMemo(
    () => (row?.kind === 'process' ? mergeMarks(found, row.foldedExecIds, row.process.exec_id) : undefined),
    [found, row],
  )

  // The marks are part of the picture: the tree waits for its entries, but shows itself without them when they fail.
  if (tree.status !== 'ready') {
    return (
      <Region>
        <Blocked read={tree} />
      </Region>
    )
  }
  if (entries.status === 'loading') {
    return (
      <Region>
        <StatePanel state="loading" />
      </Region>
    )
  }
  // The case is named once the desk has answered, so the sentence never changes its words under the reader.
  const answered = insight.status !== 'loading'
  const caseLabel = insight.status === 'ready' ? insight.data.caseLabel : undefined
  const lit = process === undefined || !answered ? '' : ` The highlighted path leads to ${caseLabel === undefined ? 'the selected process' : `the process in ${printable(caseLabel)}`}.`
  const footer: ReactNode[] = []
  if (tree.data.truncated) footer.push(<span key="tree">{TRUNCATED_TREE}</span>)
  if (entries.truncated) footer.push(<span key="entries">{TRUNCATED_ENTRIES}</span>)
  if (tree.failure !== undefined) {
    footer.push(
      <span key="tree-failure" role="alert" className="text-danger">
        {tree.failure.message}
      </span>,
      <InlineRetry key="tree-retry" onRetry={() => tree.failure?.retry()} />,
    )
  }
  if (entries.status === 'error' || (entries.status === 'ready' && entries.message !== undefined)) {
    footer.push(
      <span key="marks" role="alert" className="text-danger">
        {entries.status === 'error' ? NO_MARKS : entries.message}
      </span>,
      <InlineRetry key="retry" onRetry={() => entries.retry()} />,
    )
  }

  return (
    <>
      <p className="m-0 max-w-[78ch] text-[15px] leading-[22px]">
        Processes recorded in <span className="font-mono text-[14px]">{name}</span>
        {`${since === undefined ? '' : ` since ${clockMinutes(since)}`}, grouped by parent process.${lit}`}
      </p>
      <div className="flex flex-wrap items-start gap-[16px]">
        {rows.length === 0 ? (
          <section aria-label="Lineage" className="min-w-0 flex-[3_1_560px]">
            <StatePanel state="empty">{NO_PROCESS}</StatePanel>
          </section>
        ) : (
          <Panel as="section" aria-label="Lineage" className="min-w-0 flex-[3_1_560px] overflow-x-auto">
            <TreeRows
              rows={rows}
              marks={found}
              since={since}
              selected={selected}
              onSelect={(id) => {
                setStep(id)
                setParams(
                  (current) => {
                    const next = new URLSearchParams(current)
                    next.set('process', id)
                    return next
                  },
                  { replace: true },
                )
              }}
              footer={(unobserved || footer.length > 0) && <TreeFooter unobserved={unobserved}>{footer}</TreeFooter>}
            />
          </Panel>
        )}
        <SelectedProcess
          process={process}
          depth={row?.depth ?? 0}
          parent={parent?.kind === 'process' ? parent.process : undefined}
          mark={selectedMark}
          insight={insight}
        />
      </div>
    </>
  )
}

/** Process tree (ProcessTree:25-85): a container's lineage, with the selected process beside it. */
export function TreePage() {
  const { container } = useParams()
  const containers = useContainers()
  const [params] = useSearchParams()
  const selected = params.get('process')
  const entries = useContainerEntries(container)
  const selectedEntry = selected ? entries.entries.find((entry) => entry.process.exec_id === selected) : undefined
  useHelpSelection({ entry_id: selectedEntry?.id })
  const list = containers.status === 'ready' ? containers.data : undefined
  // On a live ledger the tree, its marks and the containers follow what arrives.
  useContainerFreshness(container, list)
  const first = list?.[0]
  // `/tree` opens the first container.
  if (container === undefined && first !== undefined) return <Navigate to={`/tree/${encodeURIComponent(first.id)}`} replace />
  // The address may name the container by its short or full ID; the API and this page match it by prefix.
  const known = list === undefined ? undefined : findContainer(list, container)
  const name = known === undefined || known.name === '' ? printable(shortContainerId(known?.id ?? container ?? '')) : printable(known.name)

  return (
    <>
      <PageHeader seal={<SectionSeal icon="watch" size={32} />} title="Process tree">
        <AssistLink section="tree" entry={selectedEntry?.id} />
        {list !== undefined && <ContainerSelect containers={list} current={known?.id ?? container} />}
      </PageHeader>
      {container !== undefined && <TreeBody key={container} container={container} name={name} entries={entries} />}
      {container === undefined && containers.status === 'ready' && <StatePanel state="empty">{NO_CONTAINER}</StatePanel>}
      {container === undefined && containers.status !== 'ready' && <Blocked read={containers} />}
    </>
  )
}
