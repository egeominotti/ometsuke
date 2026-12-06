import { useQuery } from '@tanstack/react-query'
import type { ChangeEvent } from 'react'
import { NotAvailableError, ProblemError } from '@/api/client'
import type { components } from '@/api/generated/schema'
import { messageOf } from '@/api/hooks/loadable'
import { useActiveNode } from '@/api/nodeScope'
import { useClient } from '@/api/provider'
import { Field, InputWell, Select, TextInput } from '@/components/Field'
import { FilterIcon } from '@/components/icons/generated'
import { Panel } from '@/components/Panel'
import { TextButton } from '@/components/TextButton'
import { printable } from '@/domain/ids'

type Kind = components['schemas']['Kind']

// Every kind of the contract, in its order; a Record so that a kind added there fails to compile here.
const CONTRACT_KINDS: Record<Kind, true> = {
  exec: true,
  exit: true,
  kprobe: true,
  tracepoint: true,
  uprobe: true,
  lsm: true,
  usdt: true,
  loader: true,
}
const KINDS = Object.keys(CONTRACT_KINDS)

const EVERY_KIND = 'Every kind'
const EVERY_POLICY = 'Every policy'
// Reference section 4: the words of each choice and the parameter it writes.
const SEVERITIES = [
  { label: 'Every severity', param: undefined },
  { label: 'Medium and above', param: 'medium' },
  { label: 'High and above', param: 'high' },
  { label: 'Critical only', param: 'critical' },
] as const

const FILTER_REFRESH_MS = 30_000

export type FilterName = 'kind' | 'policy' | 'severity' | 'container' | 'node'

/** The container the address filters on, as shown: its name (printable, empty when it has none) and ID. */
export interface ContainerFilter {
  name: string
  /** The short ID of a listed container, or the address's value (printable) when the API lists none. */
  id: string
}

export interface FiltersProps {
  kind?: string
  policy?: string
  severity?: string
  /** The container the address filters on; no mockup draws it, so without one the bar is the mockup's. */
  container?: ContainerFilter
  /** The fleet node the address filters on; shown only when present. */
  node?: string
  /** The policy names seen in the entries loaded so far. */
  policies: string[]
  onChange: (name: FilterName, value: string | undefined) => void
}

/** The choices with the address's value among them, also when this interface does not know it. */
const withCurrent = (choices: string[], current: string | undefined): string[] =>
  current === undefined || choices.includes(current) ? choices : [...choices, current]

/**
 * The filter bar (Events:32-52). The address holds the filters; each option is its own value, as
 * in the mockup, and the first one of a list writes no parameter.
 */
export function Filters({ kind, policy, severity, container, node, policies, onChange }: FiltersProps) {
  const client = useClient()
  const activeNode = useActiveNode()
  const filter = useQuery({
    queryKey: ['agent', 'filter'],
    queryFn: () => client.agent.filter(),
    refetchInterval: (q) => {
      const err = q.state.error
      if (err instanceof NotAvailableError) return false
      if (err instanceof ProblemError && [401, 403, 404, 501].includes(err.problem.status)) return false
      return FILTER_REFRESH_MS
    },
  })
  const filterText = filter.isSuccess ? printable(filter.data) : ''
  const filterHint = filter.isError
    ? printable(filter.error instanceof NotAvailableError ? filter.error.why.heading : messageOf(filter.error))
    : filter.isPending ? 'Reading the Tetragon filter' : 'No Tetragon filter configured'
  const pick = (name: FilterName, every: string) => (event: ChangeEvent<HTMLSelectElement>) =>
    onChange(name, event.target.value === every ? undefined : event.target.value)
  const level = SEVERITIES.find((s) => s.param === severity) ?? SEVERITIES[0]

  return (
    <Panel aria-busy={filter.isPending ? true : undefined} className="flex flex-wrap items-end gap-[12px] px-[16px] py-[12px]">
      <Field
        label={activeNode !== null ? 'Tetragon collection filter (hub, read-only)' : 'Tetragon collection filter (read-only)'}
        htmlFor="ev-filter"
        className="min-w-0 flex-[3_1_320px]"
      >
        <InputWell icon={<FilterIcon size={16} />}>
          <TextInput
            id="ev-filter"
            bare
            mono
            readOnly
            disabled={!filter.isSuccess}
            value={filterText}
            placeholder={filterText === '' ? filterHint : undefined}
          />
        </InputWell>
      </Field>
      <Field label="Kind" htmlFor="ev-type" className="flex-[1_1_150px]">
        <Select id="ev-type" value={kind ?? EVERY_KIND} onChange={pick('kind', EVERY_KIND)}>
          {[EVERY_KIND, ...withCurrent(KINDS, kind)].map((k) => (
            // A kind may come from the address: it is shown printable and kept whole as the value.
            <option key={k} value={k}>
              {printable(k)}
            </option>
          ))}
        </Select>
      </Field>
      <Field label="Policy" htmlFor="ev-policy" className="flex-[1_1_150px]">
        <Select id="ev-policy" value={policy ?? EVERY_POLICY} onChange={pick('policy', EVERY_POLICY)}>
          {[EVERY_POLICY, ...withCurrent(policies, policy)].map((p) => (
            // A name seen in an entry is event text: it is shown printable and kept whole as the value.
            <option key={p} value={p}>
              {printable(p)}
            </option>
          ))}
        </Select>
      </Field>
      <Field label="Severity" htmlFor="ev-sev" className="flex-[1_1_150px]">
        <Select
          id="ev-sev"
          value={level.label}
          onChange={(event) => onChange('severity', SEVERITIES.find((s) => s.label === event.target.value)?.param)}
        >
          {SEVERITIES.map((s) => (
            <option key={s.label}>{s.label}</option>
          ))}
        </Select>
      </Field>
      {container !== undefined && <ContainerChip container={container} onClear={() => onChange('container', undefined)} />}
      {node !== undefined && <NodeChip node={node} onClear={() => onChange('node', undefined)} />}
    </Panel>
  )
}

function NodeChip({ node, onClear }: { node: string; onClear: () => void }) {
  return (
    <div role="group" aria-labelledby="ev-node" className="flex min-w-0 flex-[1_1_150px] flex-col gap-[4px]">
      <span id="ev-node" className="text-label text-ink-muted uppercase">
        Node
      </span>
      <div className="flex h-[32px] min-w-0 items-center gap-[12px]">
        <span className="min-w-0 truncate font-mono text-[12px] text-ink">{printable(node)}</span>
        <TextButton onClick={onClear}>Clear</TextButton>
      </div>
    </div>
  )
}

/**
 * The container filter, which the tree's "Its entries in the ledger" sets: no mockup draws it, so
 * it takes the bar's own language, a `label` over the value as the selected entry prints a
 * container (Events:106), and a "Clear" that drops it from the address.
 */
function ContainerChip({ container, onClear }: { container: ContainerFilter; onClear: () => void }) {
  return (
    <div role="group" aria-labelledby="ev-container" className="flex min-w-0 flex-[1_1_150px] flex-col gap-[4px]">
      <span id="ev-container" className="text-label text-ink-muted uppercase">
        Container
      </span>
      <div className="flex h-[32px] min-w-0 items-center gap-[12px]">
        <span className="min-w-0 truncate">
          {container.name !== '' && `${container.name} `}
          <span className="font-mono text-[12px] text-ink-muted">{container.id}</span>
        </span>
        <TextButton onClick={onClear}>Clear</TextButton>
      </div>
    </div>
  )
}
