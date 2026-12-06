import type { components } from '@/api/generated/schema'
import { useDensity } from '@/api/hooks/useDensity'
import type { Loadable } from '@/api/hooks/loadable'
import { usePending } from '@/api/hooks/usePending'
import { useClient } from '@/api/provider'
import { Button } from '@/components/Button'
import { DensityStrip } from '@/components/DensityStrip'
import { Panel } from '@/components/Panel'
import { RichText } from '@/components/RichText'
import { InlineRetry } from '@/components/TextButton'
import { axisLabels, densityColumns, densitySummary, legendWords, windowWords } from '@/domain/density'
import { count } from '@/domain/ids'
import type { Part, Sentence } from '@/domain/sentence'
import { useDeskOverview } from './Desk'
import { usePoliciesOverview } from './KernelPolicies'

type Density = components['schemas']['Density']

/** A count in mono, then words: the sentence's own part for the number (Main:32). */
type WatchPart = Part | { mono: string }

/** The clause of an area that answered; one that did not, or has no backend, adds nothing. */
const clauseOf = (area: Loadable<{ clause: Sentence }>): Sentence => (area.status === 'ready' ? area.data.clause : [])

/** Adjacent strings as one: each run of words is one text node, as in the mockup. */
function joined(parts: WatchPart[]): WatchPart[] {
  return parts.reduce<WatchPart[]>((out, part) => {
    const last = out.at(-1)
    if (typeof part === 'string' && typeof last === 'string') out[out.length - 1] = last + part
    else if (part !== '') out.push(part)
    return out
  }, [])
}

/**
 * The window, the count, then the clauses of the policies, the health and the desk (Main:32):
 * "In the last 15 minutes the kernel reported 6,180 events through 5 policies. None were lost. …"
 */
function sentenceOf(d: Density, now: Date, policies: Sentence, health: Sentence, desk: Sentence): WatchPart[] {
  const reported = `${windowWords(d, now)} the kernel reported `
  const total: WatchPart[] = d.total === 0 ? ['no events'] : [{ mono: count(d.total) }, d.total === 1 ? ' event' : ' events']
  const after = (clause: Sentence): WatchPart[] => (clause.length === 0 ? [] : [' ', ...clause])
  return joined([reported, ...total, ...policies, '.', ...after(health), ...after(desk)])
}

function Words({ parts }: { parts: WatchPart[] }) {
  return parts.map((part, i) =>
    typeof part !== 'string' && 'mono' in part ? (
      <span key={i} className="font-mono">
        {part.mono}
      </span>
    ) : (
      <RichText key={i} value={[part]} />
    ),
  )
}

const LEGEND = [
  { level: 'bg-(--figure-routine)', words: 'routine' },
  { level: 'bg-warning', words: 'medium severity' },
  { level: 'bg-danger', words: 'high or critical' },
]

function Counts({ density, clauses }: { density: Density; clauses: [Sentence, Sentence, Sentence] }) {
  const client = useClient()
  const { perSquare, columns } = densityColumns(density)
  const summary = densitySummary(density)
  return (
    <>
      <p className="m-0 max-w-[78ch] text-[15px] leading-[22px]">
        <Words parts={sentenceOf(density, client.now(), ...clauses)} />
      </p>
      <DensityStrip columns={columns} />
      {/* The strip is a picture; this is what it shows, for a screen reader. Out of the flow, it changes no pixel. */}
      {summary !== '' && <p className="sr-only">{summary}</p>}
      <div className="flex justify-between font-mono text-code-sm text-ink-muted">
        {/* A short window can name the same minute twice. */}
        {axisLabels(density).map((label, i) => (
          <span key={i}>{label}</span>
        ))}
      </div>
      <div className="flex flex-wrap gap-x-[20px] gap-y-[4px] text-caption text-ink-muted">
        <span>{legendWords(density.bucket_seconds, perSquare)}</span>
        {LEGEND.map(({ level, words }) => (
          <span key={words} className="inline-flex items-center gap-[6px]">
            <span className={`size-[8px] ${level}`} />
            {words}
          </span>
        ))}
      </div>
    </>
  )
}

/** The watch (Main:31-51): what the kernel reported in the window, as a sentence and as a strip. */
export function Watch({ windowSeconds, realtime }: { windowSeconds?: number; realtime?: boolean }) {
  const density = useDensity(windowSeconds, realtime)
  const policies = usePoliciesOverview()
  const health = usePending(['health', 'overview'], (c) => c.health.overview())
  const desk = useDeskOverview()
  const busy = [density, policies, health, desk].some((read) => read.status === 'loading')
  return (
    <Panel as="section" aria-label="The watch" aria-busy={busy ? true : undefined} className="flex flex-col gap-[12px] px-[20px] py-[16px]">
      {density.status === 'loading' && (
        <p role="status" className="m-0 text-ink-muted">
          Reading the ledger
        </p>
      )}
      {density.status === 'error' && (
        <div className="flex flex-col items-start gap-[12px]">
          <p role="alert" className="m-0 text-danger">
            {density.message}
          </p>
          <Button variant="outline" onClick={() => density.retry()}>
            Try again
          </Button>
        </div>
      )}
      {density.status === 'ready' && (
        <>
          <Counts density={density.data} clauses={[clauseOf(policies), clauseOf(health), clauseOf(desk)]} />
          {density.failure !== undefined && (
            <div role="alert" className="flex flex-wrap items-center gap-[10px] border-t border-border pt-[8px] text-caption text-danger">
              <span>{density.failure.message}</span>
              <InlineRetry onRetry={() => density.failure?.retry()} />
            </div>
          )}
        </>
      )}
    </Panel>
  )
}
