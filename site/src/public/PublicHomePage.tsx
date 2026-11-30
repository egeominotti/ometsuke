import { useState } from 'react'
import { PublicBuyers } from './PublicBuyers'
import { PublicCompliance } from './PublicCompliance'
import { PublicDashboardPreview, type DashTab } from './PublicDashboardPreview'
import { PublicHero } from './PublicHero'
import { PublicHowItWorks } from './PublicHowItWorks'
import { PublicPilotSection } from './PublicPilotSection'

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
      <PublicHowItWorks onSelectConsoleTab={openConsoleTab} />
      <PublicDashboardPreview activeTab={dashTab} onTabChange={setDashTab} />
      <PublicBuyers />
      <PublicCompliance />
      <PublicPilotSection />
    </div>
  )
}
