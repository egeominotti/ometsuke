import { useState } from 'react'
import { AppLink } from '@/components/AppLink'
import { Button } from '@/components/Button'
import { PageHeader } from '@/components/PageHeader'
import { SectionSeal } from '@/components/SectionSeal'
import { AIAgentsPanel } from './AIAgentsPanel'
import { CompliancePanel, GitOpsWormPanel } from './ComplianceGitOpsPanel'
import { FourEyesPanel } from './FourEyesPanel'

type GovTab = 'ai-agents' | 'four-eyes' | 'compliance' | 'gitops-worm'

export function GovernancePage() {
  const [tab, setTab] = useState<GovTab>('ai-agents')

  return (
    <>
      <PageHeader seal={<SectionSeal icon="enforce" size={32} />} title="AI Guard & Governance">
        <AppLink href="/nodes">Fleet nodes</AppLink>
        <AppLink href="/audit">Audit log</AppLink>
      </PageHeader>

      <div className="flex flex-wrap gap-[8px]" role="tablist" aria-label="Enterprise governance sections">
        {(
          [
            ['ai-agents', 'AI-Agent Ring 0 Guard'],
            ['four-eyes', 'Four-Eyes Seals'],
            ['compliance', 'Compliance (NIS2 / DORA / AI Act)'],
            ['gitops-worm', 'GitOps & WORM Archive'],
          ] as const
        ).map(([id, label]) => (
          <Button
            key={id}
            role="tab"
            aria-selected={tab === id}
            variant={tab === id ? 'primary' : 'outline'}
            size={28}
            onClick={() => setTab(id)}
          >
            {label}
          </Button>
        ))}
      </div>

      {tab === 'ai-agents' && <AIAgentsPanel />}
      {tab === 'four-eyes' && <FourEyesPanel />}
      {tab === 'compliance' && <CompliancePanel />}
      {tab === 'gitops-worm' && <GitOpsWormPanel />}
    </>
  )
}
