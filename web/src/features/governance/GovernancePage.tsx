import { useSearchParams } from 'react-router'
import { AppLink } from '@/components/AppLink'
import { Button } from '@/components/Button'
import { PageHeader } from '@/components/PageHeader'
import { SectionSeal } from '@/components/SectionSeal'
import { AIAgentsPanel } from './AIAgentsPanel'
import { CompliancePanel, GitOpsWormPanel } from './ComplianceGitOpsPanel'
import { FourEyesPanel } from './FourEyesPanel'
import { LateralMovementPanel } from './LateralMovementPanel'

type GovTab = 'ai-agents' | 'four-eyes' | 'lateral' | 'compliance' | 'gitops-worm'

const TABS: readonly [GovTab, string][] = [
  ['ai-agents', 'AI-Agent Ring 0 Guard'],
  ['four-eyes', 'Four-Eyes Seals'],
  ['lateral', 'Lateral Movement'],
  ['compliance', 'Compliance (NIS2 / DORA / AI Act)'],
  ['gitops-worm', 'GitOps & WORM Archive'],
]

function parseTab(raw: string | null): GovTab {
  if (raw === 'four-eyes' || raw === 'lateral' || raw === 'compliance' || raw === 'gitops-worm') return raw
  return 'ai-agents'
}

export function GovernancePage() {
  const [params, setParams] = useSearchParams()
  const tab = parseTab(params.get('tab'))

  const selectTab = (next: GovTab) => {
    setParams(
      (current) => {
        const copy = new URLSearchParams(current)
        if (next === 'ai-agents') copy.delete('tab')
        else copy.set('tab', next)
        return copy
      },
      { replace: true },
    )
  }

  return (
    <>
      <PageHeader seal={<SectionSeal icon="enforce" size={32} />} title="AI Guard & Governance">
        <AppLink href="/nodes">Fleet nodes</AppLink>
        <AppLink href="/audit">Audit log</AppLink>
      </PageHeader>

      <div className="flex flex-wrap gap-[8px]" role="tablist" aria-label="Enterprise governance sections">
        {TABS.map(([id, label]) => (
          <Button
            key={id}
            id={`gov-tab-${id}`}
            role="tab"
            aria-selected={tab === id}
            aria-controls={`gov-panel-${id}`}
            variant={tab === id ? 'primary' : 'outline'}
            size={28}
            onClick={() => selectTab(id)}
          >
            {label}
          </Button>
        ))}
      </div>

      <div id={`gov-panel-${tab}`} role="tabpanel" aria-labelledby={`gov-tab-${tab}`}>
        {tab === 'ai-agents' && <AIAgentsPanel />}
        {tab === 'four-eyes' && <FourEyesPanel />}
        {tab === 'lateral' && <LateralMovementPanel />}
        {tab === 'compliance' && <CompliancePanel />}
        {tab === 'gitops-worm' && <GitOpsWormPanel />}
      </div>
    </>
  )
}
