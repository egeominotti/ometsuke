import { usePending } from '@/api/hooks/usePending'
import { AppLink } from '@/components/AppLink'
import { ButtonLink } from '@/components/Button'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'

import { dayMinute } from '@/domain/time'

const CRUMB = { label: 'Policies', to: '/policies' }

/** Curated monitor-first TracingPolicy catalog shipped with Ometsuke, plus unproven MCP agent drafts. */
export function CatalogPicker() {
  const catalog = usePending(['catalog', 'policies'], (c) => c.catalog.policies())
  const drafts = usePending(['proposals', 'policy-drafts'], (c) => c.proposals.policyDrafts())
  return (
    <>
      <PageHeader seal={<SectionSeal icon="enforce" size={32} />} title="Policy catalog" crumb={CRUMB}>
        <AppLink href="/policies/load">Custom YAML</AppLink>
      </PageHeader>
      <p className="m-0 max-w-[78ch] text-[15px] leading-[22px]">
        Curated monitor-first TracingPolicies shipped with Ometsuke. Every template starts in watch mode and remains unproven until schema-checked, sealed and loaded on your kernel.
      </p>
      {drafts.status === 'ready' && drafts.data.length > 0 && (
        <section aria-label="Agent policy drafts" className="flex flex-col gap-[12px]">
          <h2 className="m-0 text-subtitle">Agent policy drafts (Unproven)</h2>
          {drafts.data.map((draft) => (
            <Panel key={draft.name} as="article" aria-label={printable(draft.name)} className="flex flex-col items-start gap-[10px] p-[20px]">
              <div className="flex flex-wrap items-center gap-[10px]">
                <h3 className="m-0 font-mono text-code-sm">{printable(draft.name)}</h3>
                <Tag tone="warning">{printable(draft.standing)}</Tag>
                <Tag tone="live">{printable(draft.mode)}</Tag>
                <span className="text-caption text-ink-muted">{`Proposed by ${printable(draft.agent_name)} · ${dayMinute(draft.created_at)}`}</span>
              </div>
              <p className="m-0 max-w-[72ch] text-ink-muted">{printable(draft.reason)}</p>
              <ButtonLink variant="primary" href={'/policies/load?draft=' + encodeURIComponent(draft.name)}>
                Review and seal in watch mode
              </ButtonLink>
            </Panel>
          ))}
        </section>
      )}
      {catalog.status === 'loading' && <StatePanel state="loading">Reading policy catalog</StatePanel>}
      {catalog.status === 'unavailable' && <StatePanel state="empty">{catalog.why.text}</StatePanel>}
      {catalog.status === 'error' && (
        <StatePanel state="error" onRetry={() => catalog.retry()}>
          {catalog.message}
        </StatePanel>
      )}
      {catalog.status === 'ready' && (
        <div className="flex flex-col gap-[12px]">
          {catalog.data.map((policy) => (
            <Panel key={policy.id} as="article" aria-label={printable(policy.title)} className="flex flex-col items-start gap-[10px] p-[20px]">
              <div className="flex flex-wrap items-center gap-[10px]">
                <h2 className="m-0 text-subtitle">{printable(policy.title)}</h2>
                <Tag tone="live">{printable(policy.mode)}</Tag>
                <span className="font-mono text-code-sm text-ink-muted">{printable(policy.name)}</span>
              </div>
              <p className="m-0 max-w-[72ch] text-ink-muted">{printable(policy.summary)}</p>
              <ButtonLink variant="primary" href={'/policies/load?catalog=' + encodeURIComponent(policy.id)}>
                Review and load in watch mode
              </ButtonLink>
            </Panel>
          ))}
        </div>
      )}
    </>
  )
}
