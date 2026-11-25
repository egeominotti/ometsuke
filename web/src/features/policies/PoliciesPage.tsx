import { usePending } from '@/api/hooks/usePending'
import type { PoliciesView } from '@/api/pending/policies'
import { AppLink } from '@/components/AppLink'
import { Button } from '@/components/Button'
import { NotAvailable } from '@/components/NotAvailable'
import { Notice } from '@/components/Notice'
import { useNotYet } from '@/components/NotYet'
import { PageHeader } from '@/components/PageHeader'
import { PolicyBlock } from '@/components/PolicyBlock'
import { RichText } from '@/components/RichText'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { PolicyTable } from './PolicyTable'

const TITLE = 'Policies'
const NOTHING = 'No policy is known to this host.'

function Header({ load = false }: { load?: boolean }) {
  const notYet = useNotYet()
  return (
    <PageHeader seal={<SectionSeal char="令" size={32} />} title={TITLE}>
      {/* Loading a policy needs the live Tetragon connection, which has no source yet (reference section 5). */}
      {load && (
        <Button variant="primary" onClick={notYet}>
          Load a policy
        </Button>
      )}
    </PageHeader>
  )
}

/** What each drawing of a block means (Policies:65-69). */
function Legend() {
  return (
    <div className="flex flex-wrap gap-x-[24px] gap-y-[8px] text-caption text-ink-muted">
      <span className="inline-flex items-center gap-[8px]">
        <PolicyBlock standing="enforcing" size={18} />
        A solid block acts: it kills or refuses.
      </span>
      <span className="inline-flex items-center gap-[8px]">
        <PolicyBlock standing="watching" size={18} drawing="outline" />
        An outline only records, and counts what it would have done.
      </span>
      <span className="inline-flex items-center gap-[8px]">
        <PolicyBlock standing="unproven" size={18} drawing="outline" />
        A dashed block is not in the kernel.
      </span>
    </div>
  )
}

function Policies({ view }: { view: PoliciesView }) {
  return (
    <>
      <p className="m-0 max-w-[78ch] text-[15px] leading-[22px]">
        <RichText value={view.summary} />
      </p>
      {view.rows.length === 0 ? <StatePanel state="empty">{NOTHING}</StatePanel> : <PolicyTable rows={view.rows} />}
      <Legend />
      <Notice
        inline
        aria-label="Persistence"
        title="These policies do not survive a restart of Tetragon by themselves."
        action={
          <AppLink href="/settings" className="text-[13px] leading-5">
            How that works
          </AppLink>
        }
      >
        Ometsuke keeps its own copy and loads them again when the agent comes back.
      </Notice>
    </>
  )
}

/**
 * Policies (Policies:25-75): every policy the host knows, how it stands in the kernel and what it
 * did, in the order the API sent them. Nothing here loads or switches a policy.
 */
export function PoliciesPage() {
  const view = usePending(['policies', 'list'], (c) => c.policies.list())
  if (view.status === 'unavailable') return <NotAvailable area="policies" seal="令" title={TITLE} />
  if (view.status === 'loading') {
    return (
      <>
        <Header />
        <StatePanel state="loading">Reading the policies</StatePanel>
      </>
    )
  }
  if (view.status === 'error') {
    return (
      <>
        <Header />
        <StatePanel state="error" onRetry={() => view.retry()}>
          {view.message}
        </StatePanel>
      </>
    )
  }
  return (
    <>
      <Header load />
      <Policies view={view.data} />
    </>
  )
}
