import type { Loadable } from '@/api/hooks/loadable'
import { usePending } from '@/api/hooks/usePending'
import type { PoliciesOverview, PolicyMode } from '@/api/pending/policies'
import { AppLink } from '@/components/AppLink'
import { NotAvailableInline } from '@/components/NotAvailable'
import { Panel } from '@/components/Panel'
import { PolicyBlock } from '@/components/PolicyBlock'
import { StatePanel } from '@/components/StatePanel'
import { InlineRetry } from '@/components/TextButton'
import { printable } from '@/domain/ids'
import { SectionHead } from './SectionHead'

const NOTHING = 'No policy is loaded.'

// The colour of each standing's word, as its block's (Main:169-174); a word this interface does not
// know is printed as it came, in the quiet grey (reference section 4). Whole class names for Tailwind.
const MODE: Partial<Record<string, string>> & Record<PolicyMode, string> = {
  enforcing: 'text-success',
  watching: 'text-live',
  partial: 'text-warning',
  'not loaded': 'text-danger',
}

/** What the policies say on the overview; the watch's sentence reads its clause from the same query. */
export function usePoliciesOverview(): Loadable<PoliciesOverview> {
  return usePending(['policies', 'overview'], (c) => c.policies.overview())
}

function Rows({ policies }: { policies: Loadable<PoliciesOverview> }) {
  if (policies.status === 'loading') return <StatePanel state="loading">Reading the policies</StatePanel>
  if (policies.status === 'unavailable') return <NotAvailableInline why={policies.why} />
  if (policies.status === 'error') {
    return (
      <StatePanel state="error" onRetry={() => policies.retry()}>
        {policies.message}
      </StatePanel>
    )
  }
  if (policies.data.rows.length === 0) return <StatePanel state="empty">{NOTHING}</StatePanel>
  return (
    <Panel className="flex flex-col">
      {policies.data.rows.map((row) => (
        <AppLink
          key={row.name}
          href={row.to}
          className="flex items-center gap-[12px] border-b border-border px-[16px] py-[12px] text-ink no-underline"
        >
          <PolicyBlock standing={row.mode} size={26} />
          <span className="flex min-w-0 grow flex-col">
            <span className="font-mono text-code wrap-anywhere">{printable(row.name)}</span>
            <span className="text-caption text-ink-muted">{printable(row.note)}</span>
          </span>
          <span className={`shrink-0 text-label uppercase ${(Object.hasOwn(MODE, row.mode) ? MODE[row.mode] : undefined) ?? 'text-ink-muted'}`}>{printable(row.mode)}</span>
        </AppLink>
      ))}
      <div className="px-[16px] py-[10px] text-caption text-ink-muted">A solid block is enforcing. An outline is watching only.</div>
      {policies.failure !== undefined && (
        <div role="alert" className="flex flex-wrap items-center gap-[10px] border-t border-border px-[16px] py-[8px] text-caption text-danger">
          <span>{policies.failure.message}</span>
          <InlineRetry onRetry={() => policies.failure?.retry()} />
        </div>
      )}
    </Panel>
  )
}

/** Policies in the kernel (Main:107-125): each policy as a block, its name, a note and its standing. */
export function KernelPolicies() {
  const policies = usePoliciesOverview()
  return (
    <section
      aria-label="Policies"
      aria-busy={policies.status === 'loading' ? true : undefined}
      className="flex min-w-0 flex-[1_1_320px] flex-col gap-[12px]"
    >
      <SectionHead title="Policies in the kernel" to="/policies" link="Manage" />
      <Rows policies={policies} />
    </section>
  )
}
