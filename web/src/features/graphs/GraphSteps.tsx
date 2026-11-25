import type { GraphExit, GraphStep } from '@/api/pending/graphs'
import { RouteStep } from '@/components/RouteStep'
import { printable } from '@/domain/ids'

/** Where the step sends the event on another answer (Graphs:51): a short rule, the answer, the step it leads to. */
function Exit({ exit }: { exit: GraphExit }) {
  return (
    <div className="flex items-center gap-[8px] text-caption">
      <span aria-hidden="true" className="h-px w-[12px] bg-border-strong" />
      <span className="text-ink-muted">{printable(exit.when)}</span>
      <span>{printable(exit.then)}</span>
    </div>
  )
}

/**
 * The graph as a grid of steps on the dot grid (Graphs:42-56), in the order the API sent them: a
 * question is a diamond on the line that carries its onward answer to the next step; the action
 * the graph ends in is a square with no line. `name` is the graph's, for the region's name.
 */
export function GraphSteps({ name, steps }: { name: string; steps: GraphStep[] }) {
  return (
    <section
      aria-label={name === '' ? 'Graph' : `Graph ${name}`}
      className="dot-grid grid grid-cols-[repeat(auto-fit,minmax(220px,1fr))] gap-x-0 gap-y-[20px] border border-border bg-bg p-[20px]"
    >
      {steps.map((step, index) => (
        <RouteStep
          key={index}
          kind={printable(step.kind)}
          mark={step.action ? 'action' : 'question'}
          line={!step.action}
          onward={printable(step.onward)}
          selected={step.selected}
        >
          <div className="font-semibold">{printable(step.question)}</div>
          <div className="font-mono text-caption text-ink-muted wrap-anywhere">{printable(step.rule)}</div>
          <div className="flex flex-col gap-[4px] border-t border-border pt-[8px]">
            {step.exits.map((exit, n) => (
              <Exit key={n} exit={exit} />
            ))}
          </div>
        </RouteStep>
      ))}
    </section>
  )
}
