import { usePending } from '@/api/hooks/usePending'
import type { GraphsView } from '@/api/pending/graphs'
import { Button } from '@/components/Button'
import { useNotYet } from '@/components/NotYet'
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

function Header({ replay = false }: { replay?: boolean }) {
  const notYet = useNotYet()
  return (
    <PageHeader seal={<SectionSeal char="判" size={32} />} title={TITLE}>
      {/* Replaying needs the judge, which has no source yet (reference section 5). */}
      {replay && (
        <Button variant="outline" strong onClick={notYet}>
          Replay 200 recorded events
        </Button>
      )}
    </PageHeader>
  )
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
  const view = usePending(['graphs', 'view'], (c) => c.graphs.view())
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
            <Header replay />
            <Graph view={data} />
          </>
        )
      }
    </PageStates>
  )
}
