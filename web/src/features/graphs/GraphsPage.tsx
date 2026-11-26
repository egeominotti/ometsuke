import { useSearchParams } from 'react-router'
import { usePending } from '@/api/hooks/usePending'
import type { GraphsView } from '@/api/pending/graphs'
import type { ReactNode } from 'react'
import { Replay } from './Replay'
import { PageHeader } from '@/components/PageHeader'
import { PageStates } from '@/components/PageStates'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { printable } from '@/domain/ids'
import { AnswersPanel } from './AnswersPanel'
import { GraphSteps } from './GraphSteps'
import { GraphTabs } from './GraphTabs'
import { QuestionPanel } from './QuestionPanel'

const TITLE = 'Decision graphs'
const NO_GRAPH = 'No decision graph is defined yet.'

function Header({ children }: { children?: ReactNode }) {
  return <PageHeader seal={<SectionSeal char="判" size={32} />} title={TITLE}>{children}</PageHeader>
}

function Graph({ view }: { view: GraphsView }) {
  const shown = view.graphs.find((g) => g.selected)
  return (
    <>
      <GraphTabs graphs={view.graphs} />
      <p className="m-0 max-w-[78ch] text-[15px] leading-[22px]">{printable(view.intro)}</p>
      <GraphSteps name={printable(shown?.name ?? '')} steps={view.steps} />
      <div className="flex flex-wrap items-start gap-[16px]">
        <QuestionPanel question={view.question} />
        <AnswersPanel answers={view.answers} />
      </div>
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
    <PageStates view={view} area="graphs" seal="判" title={TITLE} header={<Header />} reading="Reading the graphs">
      {(data) =>
        data.graphs.length === 0 ? (
          <>
            <Header />
            <StatePanel state="empty">{NO_GRAPH}</StatePanel>
          </>
        ) : (
          <>
            <Replay key={graph ?? ''} graph={data.graphs.find((g) => g.selected)?.name} header={(button) => <Header>{button}</Header>} />
            <Graph view={data} />
          </>
        )
      }
    </PageStates>
  )
}
