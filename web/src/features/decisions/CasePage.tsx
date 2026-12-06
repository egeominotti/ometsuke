import type { ReactNode } from 'react'
import type { Loadable } from '@/api/hooks/loadable'
import { useDeskRead } from '@/api/hooks/usePending'
import type { CaseView } from '@/api/pending/desk'
import { PageHeader } from '@/components/PageHeader'
import { PageStates } from '@/components/PageStates'
import { SectionSeal } from '@/components/SectionSeal'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { caseStatusLook } from '@/domain/words'
import { CaseEvidence } from './CaseEvidence'
import { CaseRecommendations } from './CaseRecommendations'
import { CaseRoute } from './CaseRoute'
import { CaseSeal } from './CaseSeal'
import { CaseSummary } from './CaseSummary'

const CRUMB = { label: 'Decisions', to: '/decisions' }

function Header({ title, children }: { title: string; children?: ReactNode }) {
  return (
    <PageHeader seal={<SectionSeal icon="decision" size={32} />} title={title} crumb={CRUMB}>
      {children}
    </PageHeader>
  )
}

/** One case as the desk answers it; the page and its document title read the same query. */
export function useCase(id: string): Loadable<CaseView> {
  return useDeskRead(['case', id], (c) => c.desk.case(id), (c) => c.status === 'sealed')
}

/** The page's name: the case's own label once it is read, else `fallback` (from the address). */
export function useCaseTitle(id: string, fallback: string): string {
  const view = useCase(id)
  return view.status === 'ready' ? printable(view.data.label) : fallback
}

function Case({ view }: { view: CaseView }) {
  const status = caseStatusLook(view.status)
  return (
    <>
      <Header title={printable(view.label)}>
        <Tag tone={status.tone} size="head">
          {printable(status.words)}
        </Tag>
      </Header>
      <CaseSummary view={view} />
      <CaseRoute view={view} />
      <CaseRecommendations caseId={view.id} />
      <div className="flex flex-wrap items-start gap-[16px]">
        {/* Keyed by the case, so a question or a reason typed for one case never goes with another. */}
        <CaseEvidence key={`evidence-${view.id}`} view={view} />
        <CaseSeal key={`seal-${view.id}`} view={view} />
      </div>
    </>
  )
}

/**
 * One case (DecisionDetail:25-158): what it is about, the route it took, the entries it rests on
 * and the place for your seal. `title` names the page while the case is not read yet.
 */
export function CasePage({ id, title }: { id: string; title: string }) {
  const view = useCase(id)
  return (
    <PageStates view={view} area="decisions" seal="decision" title={title} header={<Header title={title} />} reading="Reading the case">
      {(data) => <Case view={data} />}
    </PageStates>
  )
}
