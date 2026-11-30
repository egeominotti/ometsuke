import { useState } from 'react'
import { PublicBuyers } from './PublicBuyers'
import { PublicComparison } from './PublicComparison'
import { PublicCompliance } from './PublicCompliance'
import { PublicDashboardPreview, type DashTab } from './PublicDashboardPreview'
import { PublicEdgeAndMetrics } from './PublicEdgeAndMetrics'
import { PublicHero } from './PublicHero'
import { PublicHowItWorks } from './PublicHowItWorks'
import { PublicPilotSection } from './PublicPilotSection'
import { PublicScenarios } from './PublicScenarios'

export function PublicHomePage() {
  const [dashTab, setDashTab] = useState<DashTab>('kernel')

  const openConsoleTab = (tab: DashTab) => {
    setDashTab(tab)
    const el = document.getElementById('live-demo')
    if (el) el.scrollIntoView({ behavior: 'smooth' })
  }

  return (
    <div className="w-full">
      <PublicHero />
      <PublicScenarios onSelectConsoleTab={openConsoleTab} />
      <PublicEdgeAndMetrics />
      <PublicDashboardPreview activeTab={dashTab} onTabChange={setDashTab} />
      <PublicComparison />
      <PublicHowItWorks onSelectConsoleTab={openConsoleTab} />
      <PublicBuyers />
      <PublicCompliance />
      <PublicPilotSection />
    </div>
  )
}
