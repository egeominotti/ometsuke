import type { ReactNode } from 'react'
import { usePending } from '@/api/hooks/usePending'
import { NotAvailable } from '@/components/NotAvailable'
import { PageHeader } from '@/components/PageHeader'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { CaseEvidence } from './CaseEvidence'
import { CaseRoute } from './CaseRoute'
import { CaseSeal } from './CaseSeal'
import { CaseSummary } from './CaseSummary'

const CRUMB = { label: 'Decisions', to: '/decisions' }

function Header({ title, children }: { title: string; children?: ReactNode }) {
  return (
    <PageHeader seal={<SectionSeal char="判" size={32} />} title={title} crumb={CRUMB}>
      {children}
    </PageHeader>
  )
}

/**
 * One case (DecisionDetail:25-158): what it is about, the route it took, the entries it rests on
 * and the place for your seal. `title` names the page while the case is not read yet.
 */
export function CasePage({ id, title }: { id: string; title: string }) {
  const view = usePending(['desk', 'case', id], (c) => c.desk.case(id))
  if (view.status === 'unavailable') return <NotAvailable area="decisions" seal="判" title={title} />
  if (view.status === 'loading') {
    return (
      <>
        <Header title={title} />
        <StatePanel state="loading">Reading the case</StatePanel>
      </>
    )
  }
  if (view.status === 'error') {
    return (
      <>
        <Header title={title} />
        <StatePanel state="error" onRetry={() => view.retry()}>
          {view.message}
        </StatePanel>
      </>
    )
  }
  const data = view.data
  return (
    <>
      <Header title={printable(data.label)}>
        <Tag tone="warning" size="head">
          {printable(data.status)}
        </Tag>
      </Header>
      <CaseSummary view={data} />
      <CaseRoute view={data} />
      <div className="flex flex-wrap items-start gap-[16px]">
        {/* Keyed by the case, so a question or a reason typed for one case never goes with another. */}
        <CaseEvidence key={`evidence-${data.id}`} view={data} />
        <CaseSeal key={`seal-${data.id}`} view={data} />
      </div>
    </>
  )
}
