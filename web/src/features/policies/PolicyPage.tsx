import type { ReactNode } from 'react'
import { usePending } from '@/api/hooks/usePending'
import type { PolicyView } from '@/api/pending/policies'
import { ButtonLink } from '@/components/Button'
import { PageHeader } from '@/components/PageHeader'
import { PageStates } from '@/components/PageStates'
import { PolicyBlock } from '@/components/PolicyBlock'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { policyStandingLook } from '@/domain/words'
import { PolicyProof } from './PolicyProof'
import { PolicyText } from './PolicyText'
import { blockStanding, policyPath } from './policyWords'

const CRUMB = { label: 'Policies', to: '/policies' }

function Header({ name, block, children }: { name: string; block?: ReactNode; children?: ReactNode }) {
  return (
    <PageHeader seal={block} title={printable(name)} crumb={CRUMB} mono>
      {children}
    </PageHeader>
  )
}

function Policy({ view }: { view: PolicyView }) {
  const look = policyStandingLook(view.standing)
  // A solid block acts (Policies:66): only an enforcing policy is drawn with its faces.
  const block = (
    <PolicyBlock
      standing={blockStanding(view.standing)}
      size={40}
      drawing={view.standing === 'enforcing' ? 'faces' : 'outline'}
      strokeWidth={1}
    />
  )
  return (
    <>
      <Header name={view.name} block={block}>
        <Tag tone={look.tone} filled={look.filled} size="head">
          {printable(view.standing)}
        </Tag>
        {/* The API says whether the policy may be switched; only the sealed switch does it (AGENTS.md hard rules 3, 4). */}
        {view.canEnforce && (
          <ButtonLink variant="primary" href={`${policyPath(view.name)}/enforce`}>
            Switch to enforce
          </ButtonLink>
        )}
        {view.standing === 'enforcing' && (
          <ButtonLink variant="outline" href={`${policyPath(view.name)}/watch`}>
            Return to watching
          </ButtonLink>
        )}
      </Header>
      <p className="m-0 max-w-[78ch] text-[15px] leading-[22px]">{printable(view.description)}</p>
      {!view.canEnforce && view.whyNot !== undefined && <p className="m-0 max-w-[78ch] text-ink-muted">{printable(view.whyNot)}</p>}
      <div className="flex flex-wrap items-start gap-[16px]">
        <PolicyText name={view.name} text={view.text} meta={view.meta} />
        <PolicyProof view={view} />
      </div>
    </>
  )
}

/**
 * One policy (PolicyDetail:25-113): its standing, the text the kernel loaded, the proof it owes
 * before it may enforce, its hooks and what it would have done. `name` comes from the address.
 */
export function PolicyPage({ name }: { name: string }) {
  const view = usePending(['policies', 'policy', name], (c) => c.policies.policy(name))
  return (
    <PageStates view={view} area="policies" seal="enforce" title={`Policy ${printable(name)}`} header={<Header name={name} />} reading="Reading the policy">
      {(data) => <Policy view={data} />}
    </PageStates>
  )
}
