import { AssistLink } from '@/features/assistant/AssistLink'
import { useSearchParams } from 'react-router'
import { usePending } from '@/api/hooks/usePending'
import type { GraphsView } from '@/api/pending/graphs'
import type { ReactNode } from 'react'
import { Replay } from './Replay'
import { AppLink } from '@/components/AppLink'
import { PageHeader } from '@/components/PageHeader'
import { PageStates } from '@/components/PageStates'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { printable } from '@/domain/ids'
import { AnswersPanel } from './AnswersPanel'
import { DecisionDiagram } from './DecisionDiagram'
import { GraphSteps } from './GraphSteps'
import { GraphTabs } from './GraphTabs'
import { QuestionPanel } from './QuestionPanel'

const TITLE = 'Decision graphs'
const NO_GRAPH = 'No decision graph is defined yet.'

function Header({ graph, children }: { graph?: string; children?: ReactNode }) {
  const editHref = graph ? '/graphs/editor?graph=' + encodeURIComponent(graph) : '/graphs/editor'
  const compareHref = graph ? '/graphs/compare?graph=' + encodeURIComponent(graph) : '/graphs/compare'
  return (
    <PageHeader seal={<SectionSeal icon="decision" size={32} />} title={TITLE}>
      <AppLink href={compareHref}>Compare</AppLink>
      <AppLink href={editHref}>Edit</AppLink>
      <AppLink href="/graphs/catalog">Catalog</AppLink>
      <AssistLink section="graphs" />
      {children}
    </PageHeader>
  )
}

function Graph({ view }: { view: GraphsView }) {
  const shown = view.graphs.find((g) => g.selected)
  const readings = <div className="flex flex-wrap items-start gap-[16px]">
    <QuestionPanel question={view.question} title={view.topology ? 'Pinned judge and thresholds' : undefined} />
    <AnswersPanel answers={view.answers} />
  </div>
  return (
    <>
      <GraphTabs graphs={view.graphs} />
      <p className="m-0 max-w-[78ch] text-[15px] leading-[22px]">{printable(view.intro)}</p>
      {view.topology ? <DecisionDiagram key={view.topology.name + '/' + String(view.topology.revision)} graph={view.topology} />
        : <GraphSteps name={printable(shown?.name ?? '')} steps={view.steps} />}
      {view.topology ? view.question.judge && <section aria-label="Judgment history" className="flex flex-col gap-[12px]">
        <div><p className="m-0 text-label text-ink-muted uppercase">Judgment history</p>
          <h2 className="m-0 text-subtitle">{printable(view.question.title)}</h2></div>
        {readings}
      </section> : readings}
    </>
  )
}

/**
 * Decision graphs (Graphs:25-101): the graphs, the steps of the one shown, its selected question
 * and how that question answered. Everything is drawn as the API sent it; nothing here edits a graph.
 */
export function GraphsPage() {
  const [params] = useSearchParams()
  const graph = params.get('graph') ?? undefined
  const view = usePending(['graphs', 'view', graph], (c) => c.graphs.view(graph))
  return (
    <PageStates view={view} area="graphs" seal="decision" title={TITLE} header={<Header />} reading="Reading the graphs">
      {(data) =>
        data.graphs.length === 0 ? (
          <>
            <Header />
            <StatePanel state="empty">{NO_GRAPH}</StatePanel>
          </>
        ) : (
          <>
            <Replay key={graph ?? ''} graph={data.graphs.find((g) => g.selected)?.name} header={(button) => <Header graph={data.graphs.find((g) => g.selected)?.name}>{button}</Header>} />
            <Graph view={data} />
          </>
        )
      }
    </PageStates>
  )
}
