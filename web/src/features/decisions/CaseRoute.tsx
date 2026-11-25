import type { CaseStep, CaseView } from '@/api/pending/desk'
import { AppLink } from '@/components/AppLink'
import { Gauge } from '@/components/Gauge'
import { RouteStep } from '@/components/RouteStep'
import { printable } from '@/domain/ids'

const NUMBER = 'font-mono text-metric'
const NOTE = 'text-caption text-ink-muted'

/** What a step found: the answer read from the event, the judge's probability on its gauge, or the action's target. */
function Finding({ step }: { step: CaseStep }) {
  if ('answer' in step) return <div className={NUMBER}>{printable(step.answer)}</div>
  if ('probability' in step) {
    return (
      <>
        <div className={NUMBER}>{step.probability.toFixed(2)}</div>
        <Gauge value={step.probability} low={step.low} high={step.high} />
      </>
    )
  }
  return <div className="font-mono text-code">{printable(step.target)}</div>
}

/**
 * The route this event took (DecisionDetail:55-104): one step per question of the graph, in the
 * order the API sent them, each a diamond on the line to the next; the proposed action ends it.
 */
export function CaseRoute({ view }: { view: CaseView }) {
  return (
    <section aria-label="Route" className="flex flex-col gap-[12px]">
      <div className="flex flex-wrap items-baseline gap-[12px]">
        <h2 className="m-0 grow text-subtitle">The route this event took</h2>
        <AppLink href={view.graph.to} className="text-[13px] leading-5">
          {printable(view.graph.label)}
        </AppLink>
      </div>
      <div className="dot-grid grid grid-cols-[repeat(auto-fit,minmax(230px,1fr))] gap-x-0 gap-y-[20px] border border-border bg-bg p-[20px]">
        {view.steps.map((step, index) => {
          const last = index === view.steps.length - 1
          return (
            <RouteStep key={index} kind={printable(step.kind)} mark={'target' in step ? 'action' : 'question'} line={!last}>
              <div className="font-semibold">{printable(step.question)}</div>
              <Finding step={step} />
              <div className={NOTE}>{printable(step.note)}</div>
            </RouteStep>
          )
        })}
      </div>
    </section>
  )
}
