import { useMutation } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { messageOf } from '@/api/hooks/loadable'
import type { GraphReplay } from '@/api/pending/graphs'
import { useClient } from '@/api/provider'
import { Button } from '@/components/Button'
import { Panel } from '@/components/Panel'
import { count, printable } from '@/domain/ids'

const OUTCOMES = [
  ['skipped', 'Outside the entry rule'],
  ['closed', 'Closed by the graph'],
  ['review', 'Proposed human review'],
  ['freeze', 'Proposed process freeze'],
  ['isolate', 'Proposed container isolation'],
  ['kill', 'Proposed process termination'],
  ['unavailable', 'Judgment unavailable'],
] as const

function Results({ result }: { result: GraphReplay }) {
  return (
    <Panel as="section" aria-label="Replay results" className="flex flex-col gap-[12px] p-[20px]">
      <h2 className="m-0 text-subtitle">Replay results</h2>
      <p className="m-0" role="status">
        {printable(result.graph)}, revision {result.revision}. Sampled {count(result.sampled)} of the newest local ledger entries.
      </p>
      <p className="m-0 max-w-[78ch] text-ink-muted">
        Rules use evidence currently in the ledger. Each judged step uses the probability recorded for that entry, graph revision and pinned judge.
        Missing judgments are counted separately. This read-only preview runs locally.
      </p>
      <dl className="m-0 grid max-w-[480px] grid-cols-[minmax(0,1fr)_auto] gap-x-[16px] gap-y-[4px]">
        {OUTCOMES.map(([key, label]) => (
          <div className="contents" key={key}><dt>{label}</dt><dd className="m-0 text-right font-mono">{count(result[key] ?? 0)}</dd></div>
        ))}
      </dl>
    </Panel>
  )
}

export function Replay({ graph, header }: { graph?: string; header: (button: ReactNode) => ReactNode }) {
  const client = useClient()
  const replay = useMutation({ mutationFn: (name: string) => client.graphs.replay(name) })
  return (
    <>
      {header(graph && (
        <Button variant="outline" strong disabled={replay.isPending} onClick={() => replay.mutate(graph)}>Replay 200 recorded events</Button>
      ))}
      {replay.isPending && <p role="status">Reading local replay evidence…</p>}
      {replay.isError && <p role="alert">{printable(messageOf(replay.error))}</p>}
      {replay.data && <Results result={replay.data} />}
    </>
  )
}
