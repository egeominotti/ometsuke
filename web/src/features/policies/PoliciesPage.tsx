import { AssistLink } from '@/features/assistant/AssistLink'
import { usePending } from '@/api/hooks/usePending'
import { useActiveNode } from '@/api/nodeScope'
import type { PoliciesView } from '@/api/pending/policies'
import { AppLink } from '@/components/AppLink'
import { ButtonLink } from '@/components/Button'
import { Notice } from '@/components/Notice'
import { PageHeader } from '@/components/PageHeader'
import { PageStates } from '@/components/PageStates'
import { PolicyBlock } from '@/components/PolicyBlock'
import { RichText } from '@/components/RichText'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { PolicyTable } from './PolicyTable'

const TITLE = 'Policies'
const NOTHING = 'No policy is known to this host.'

function Header({ load = false }: { load?: boolean }) {
  return (
    <PageHeader seal={<SectionSeal icon="enforce" size={32} />} title={TITLE}>
      <AppLink href="/protection">Protection mode</AppLink>
      <AssistLink section="policies" />
      <AppLink href="/policies/load?catalog=1">Catalog</AppLink>
      {load && <AppLink href="/policies/load?guide=1">Guided setup</AppLink>}
      {load && (
        <ButtonLink variant="primary" href="/policies/load">
          Load a policy
        </ButtonLink>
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
        title="Policy recovery after a restart"
        action={
          <AppLink href="/settings" className="text-[13px] leading-5">
            View settings
          </AppLink>
        }
      >
        Ometsuke reloads its saved policies in watch mode when Tetragon reconnects.
      </Notice>
    </>
  )
}

/**
 * Policies (Policies:25-75): every policy the host knows, how it stands in the kernel and what it
 * did, in the order the API sent them. Nothing here loads or switches a policy.
 */
export function PoliciesPage() {
  const activeNode = useActiveNode()
  const view = usePending(['policies', 'list', activeNode ?? 'local'], (c) => c.policies.list())
  return (
    <PageStates view={view} area="policies" seal="enforce" title={TITLE} header={<Header />} reading="Reading the policies">
      {(data) => (
        <>
          <Header load={activeNode === null} />
          <Policies view={data} />
        </>
      )}
    </PageStates>
  )
}
