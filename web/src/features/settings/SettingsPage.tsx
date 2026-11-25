import { usePending } from '@/api/hooks/usePending'
import { NotAvailable } from '@/components/NotAvailable'
import { PageHeader } from '@/components/PageHeader'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { Access } from './Access'
import { Judgment } from './Judgment'
import { Links } from './Links'

const TITLE = 'Settings'

function Header() {
  return <PageHeader seal={<SectionSeal char="機" size={32} />} title={TITLE} />
}

/**
 * Settings (Settings:25-84): what Ometsuke talks to, how it judges and what it keeps. The page
 * shows what is in force and changes nothing; it never shows a secret, only where one comes from.
 */
export function SettingsPage() {
  const view = usePending(['settings', 'read'], (c) => c.settings.read())
  if (view.status === 'unavailable') return <NotAvailable area="settings" seal="機" title={TITLE} />
  if (view.status === 'loading') {
    return (
      <>
        <Header />
        <StatePanel state="loading">Reading the settings</StatePanel>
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
  const { links, linksNote, judgment, access } = view.data
  return (
    <>
      <Header />
      <Links links={links} note={linksNote} />
      <div className="flex flex-wrap items-start gap-[16px]">
        <Judgment judgment={judgment} />
        <Access access={access} />
      </div>
    </>
  )
}
